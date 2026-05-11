package server

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"resty.dev/v3"
)

// --- INPUT/OUTPUT TYPES ---

type SenderOutput struct {
	Response string `json:"response"`
}

type HTTPInput struct {
	Path    string `json:"path" jsonschema:"Relative path to the Runtime Base URL (e.g., /http/test)"`
	Method  string `json:"method" jsonschema:"HTTP Method (POST, PUT, GET, DELETE). Default is POST."`
	Headers string `json:"headers" jsonschema:"JSON string representing additional headers to send"`
	Payload string `json:"payload" jsonschema:"The message body/payload to send"`
}

type SOAPInput struct {
	Path       string `json:"path" jsonschema:"Relative path to the SOAP endpoint"`
	SoapAction string `json:"soapAction" jsonschema:"SOAPAction header (optional)"`
	Payload    string `json:"payload" jsonschema:"The SOAP XML envelope"`
	Headers    string `json:"headers" jsonschema:"Additional JSON headers (optional)"`
}

type XIInput struct {
	Path          string `json:"path" jsonschema:"Relative path to the XI endpoint (e.g., /xi/receiver)"`
	Interface     string `json:"interface" jsonschema:"The SAP Interface name"`
	Namespace     string `json:"namespace" jsonschema:"The SAP Interface namespace"`
	SenderService string `json:"senderService" jsonschema:"Sender Service/Component name. Default: IS_BUDDY_TEST"`
	QoS           string `json:"qos" jsonschema:"Quality of Service (BestEffort, ExactlyOnce). Default: ExactlyOnce"`
	Payload       string `json:"payload" jsonschema:"The XML payload to send"`
}

type EventMeshInput struct {
	Name    string `json:"name" jsonschema:"Queue or Topic name (e.g., my/queue/name)"`
	Type    string `json:"type" jsonschema:"Type of destination (queue, topic). Default: queue"`
	Payload string `json:"payload" jsonschema:"The message body (JSON string usually)"`
	Headers string `json:"headers" jsonschema:"Additional JSON headers (like x-qos)"`
}

type AEMInput struct {
	Topic   string `json:"topic" jsonschema:"The topic name to publish to"`
	Payload string `json:"payload" jsonschema:"The message body"`
	Headers string `json:"headers" jsonschema:"Additional JSON headers"`
}

// --- TOOL DEFINITIONS ---

func sendCPIHttpMessageTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "send_cpi_http_message",
		Description: "Sends a generic HTTP message to a CPI Runtime endpoint. Use this for simple HTTP/HTTPS integrations.",
	}
}

func sendCPISoapMessageTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "send_cpi_soap_message",
		Description: "Sends a SOAP message to a CPI endpoint. Automatically sets Content-Type to text/xml.",
	}
}

func sendCPIXiMessageTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "send_cpi_xi_message",
		Description: "Sends a message using the XI protocol (Multipart/Related). Handles the construction of the SOAP envelope and XI headers.",
	}
}

func sendSapEventMeshMessageTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "send_sap_event_mesh_message",
		Description: "Publishes a message to SAP Event Mesh (Standard) using its REST API.",
	}
}

func sendSapAemMessageTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "send_sap_aem_message",
		Description: "Publishes a message to Advanced Event Mesh (Solace) using its REST Messaging API.",
	}
}

// --- HANDLERS ---

func SendCPIHttpMessageHandler(ctx context.Context, _ *mcp.CallToolRequest, input HTTPInput) (*mcp.CallToolResult, SenderOutput, error) {
	method := input.Method
	if method == "" {
		method = "POST"
	}

	runtimeClient, err := client.GetRuntimeInstance(ctx)
	if err != nil {
		return nil, SenderOutput{}, err
	}

	request := runtimeClient.R().SetContext(ctx)
	if input.Headers != "" {
		var headers map[string]string
		if err := json.Unmarshal([]byte(input.Headers), &headers); err == nil {
			request.SetHeaders(headers)
		}
	}
	if input.Payload != "" && (method == "POST" || method == "PUT") {
		request.SetBody(input.Payload)
	}

	resp, err := request.Execute(method, input.Path)
	if err != nil {
		return nil, SenderOutput{}, err
	}

	guid, cid := resolveTrackingIDs(ctx, resp)

	return nil, formatSenderResponse(resp, guid, cid), nil
}

func SendCPISoapMessageHandler(ctx context.Context, _ *mcp.CallToolRequest, input SOAPInput) (*mcp.CallToolResult, SenderOutput, error) {
	runtimeClient, err := client.GetRuntimeInstance(ctx)
	if err != nil {
		return nil, SenderOutput{}, err
	}

	request := runtimeClient.R().
		SetContext(ctx).
		SetHeader("Content-Type", "text/xml; charset=utf-8").
		SetBody(input.Payload)

	if input.Headers != "" {
		var headers map[string]string
		if err := json.Unmarshal([]byte(input.Headers), &headers); err == nil {
			request.SetHeaders(headers)
		}
	}

	if input.SoapAction != "" {
		request.SetHeader("SOAPAction", input.SoapAction)
	}

	resp, err := request.Post(input.Path)
	if err != nil {
		return nil, SenderOutput{}, err
	}

	guid, cid := resolveTrackingIDs(ctx, resp)

	return nil, formatSenderResponse(resp, guid, cid), nil
}

func SendCPIXiMessageHandler(ctx context.Context, _ *mcp.CallToolRequest, input XIInput) (*mcp.CallToolResult, SenderOutput, error) {
	xiSender := input.SenderService
	if xiSender == "" {
		xiSender = "IS_AGENT_TEST"
	}
	qos := input.QoS
	if qos == "" {
		qos = "ExactlyOnce"
	}

	processingMode := "asynchronous"
	if qos == "BestEffort" {
		processingMode = "synchronous"
	}

	importUuid := uuid.New().String()
	messageUuid := uuid.New().String()

	soapHeader := fmt.Sprintf(`
<SOAP:Envelope xmlns:SOAP="http://schemas.xmlsoap.org/soap/envelope/">
	<SOAP:Header xmlns:SAP="http://sap.com/xi/XI/Message/30" xmlns:SOAP="http://schemas.xmlsoap.org/soap/envelope/" xmlns:xlink="http://www.w3.org/1999/xlink">
		<SAP:Main versionMajor="003" versionMinor="001" SOAP:mustUnderstand="1">
			<SAP:MessageClass>ApplicationMessage</SAP:MessageClass>
			<SAP:ProcessingMode>%s</SAP:ProcessingMode>
			<SAP:MessageId>%s</SAP:MessageId>
			<SAP:TimeSent>%s</SAP:TimeSent>
			<SAP:Sender>
				<SAP:Service>%s</SAP:Service>
			</SAP:Sender>
			<SAP:Interface namespace="%s">%s</SAP:Interface>
		</SAP:Main>
		<SAP:ReliableMessaging SOAP:mustUnderstand="1">
			<SAP:QualityOfService>%s</SAP:QualityOfService>
		</SAP:ReliableMessaging>
	</SOAP:Header>
	<SOAP:Body>
		<SAP:Manifest xmlns:SAP="http://sap.com/xi/XI/Message/30" xmlns:xlink="http://www.w3.org/1999/xlink">
			<SAP:Payload xlink:href="cid:payload-%s@sap.com">
				<SAP:Name>MainDocument</SAP:Name>
				<SAP:Description/>
				<SAP:Type>Application</SAP:Type>
			</SAP:Payload>
		</SAP:Manifest>
	</SOAP:Body>
</SOAP:Envelope>`, processingMode, messageUuid, time.Now().Format("2006-01-02T15:04:05.000Z"), xiSender, input.Namespace, input.Interface, qos, messageUuid)

	multipartBody := fmt.Sprintf("--%s\r\n"+
		"Content-ID: <soap-%s@sap.com>\r\n"+
		"Content-Type: text/xml; charset=utf-8\r\n\r\n"+
		"%s\r\n\r\n"+
		"--%s\r\n"+
		"Content-ID: <payload-%s@sap.com>\r\n"+
		"Content-Type: application/xml\r\n\r\n"+
		"%s\r\n"+
		"--%s--", importUuid, messageUuid, strings.TrimSpace(soapHeader), importUuid, messageUuid, input.Payload, importUuid)

	runtimeClient, err := client.GetRuntimeInstance(ctx)
	if err != nil {
		return nil, SenderOutput{}, err
	}

	contentType := fmt.Sprintf("multipart/related; boundary=%s; type=\"text/xml\"; start=\"<soap-%s@sap.com>\"", importUuid, messageUuid)

	resp, err := runtimeClient.R().
		SetContext(ctx).
		SetHeader("Content-Type", contentType).
		SetBody(multipartBody).
		Post(input.Path)

	if err != nil {
		return nil, SenderOutput{}, err
	}

	guid, cid := resolveTrackingIDs(ctx, resp)

	return nil, formatSenderResponse(resp, guid, cid), nil
}

func SendSapEventMeshMessageHandler(ctx context.Context, _ *mcp.CallToolRequest, input EventMeshInput) (*mcp.CallToolResult, SenderOutput, error) {
	destType := input.Type
	if destType == "" {
		destType = "queue"
	}

	encodedName := strings.ReplaceAll(input.Name, "/", "%2F")
	path := fmt.Sprintf("/messagingrest/v1/queues/%s/messages", encodedName)
	if destType == "topic" {
		path = fmt.Sprintf("/messagingrest/v1/topics/%s/messages", encodedName)
	}

	emClient, err := client.GetEventMeshInstance(ctx)
	if err != nil {
		return nil, SenderOutput{}, err
	}

	request := emClient.R().SetContext(ctx).SetBody(input.Payload)
	if input.Headers != "" {
		var headers map[string]string
		if err := json.Unmarshal([]byte(input.Headers), &headers); err == nil {
			request.SetHeaders(headers)
		}
	}

	resp, err := request.Post(path)
	if err != nil {
		return nil, SenderOutput{}, err
	}

	return nil, SenderOutput{Response: fmt.Sprintf("Status: %d\nResponse: %s", resp.StatusCode(), resp.String())}, nil
}

func SendSapAemMessageHandler(ctx context.Context, _ *mcp.CallToolRequest, input AEMInput) (*mcp.CallToolResult, SenderOutput, error) {
	aemClient, err := client.GetAEMInstance(ctx)
	if err != nil {
		return nil, SenderOutput{}, err
	}

	request := aemClient.R().SetContext(ctx).SetBody(input.Payload)
	if input.Headers != "" {
		var headers map[string]string
		if err := json.Unmarshal([]byte(input.Headers), &headers); err == nil {
			request.SetHeaders(headers)
		}
	}

	resp, err := request.Post(input.Topic)
	if err != nil {
		return nil, SenderOutput{}, err
	}

	return nil, SenderOutput{Response: fmt.Sprintf("Status: %d\nResponse: %s", resp.StatusCode(), resp.String())}, nil
}

// --- HELPERS ---

func resolveTrackingIDs(ctx context.Context, resp *resty.Response) (string, string) {
	headerGUID := resp.Header().Get(client.HeaderSapMplID)
	correlationID := ""

	// 1. Priority: Technical Header GUID
	if headerGUID != "" {
		if cid, err := client.GetCorrelationIDByMessageID(ctx, headerGUID); err == nil {
			return headerGUID, cid
		}
	}

	// 2. Fallback: Lookup by Agent Correlation ID in Custom Headers
	agentCorrID := resp.Request.Header.Get(client.HeaderCorrelationID)
	if agentCorrID != "" {
		if msgID, cid, err := client.GetIDsByCustomHeader(ctx, client.HeaderCorrelationID, agentCorrID); err == nil {
			return msgID, cid
		}
	}

	return headerGUID, correlationID
}

func formatSenderResponse(resp *resty.Response, messageGUID, correlationID string) SenderOutput {
	agentCorrelationID := resp.Request.Header.Get(client.HeaderCorrelationID)

	responseContent := fmt.Sprintf("Status: %d\n", resp.StatusCode())
	if messageGUID != "" {
		responseContent += fmt.Sprintf("SAP MessageGuid (MPL): %s\n", messageGUID)
	}
	if correlationID != "" {
		responseContent += fmt.Sprintf("SAP Correlation ID: %s\n", correlationID)
	}
	responseContent += fmt.Sprintf("Agent Correlation ID: %s\n", agentCorrelationID)
	responseContent += fmt.Sprintf("\nResponse Body:\n%s", resp.String())

	return SenderOutput{Response: responseContent}
}
