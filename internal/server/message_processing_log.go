package server

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type MessageProcessingLogsGetInput struct{}

type MessageProcessingLogsSearchInput struct {
	MessageGuid            string `json:"messageGuid,omitempty" jsonschema:"Message GUID of the message processing log"`
	CorrelationId          string `json:"correlationId,omitempty" jsonschema:"Correlation ID"`
	IntegrationFlowId      string `json:"IntegrationFlowId,omitempty" jsonschema:"Integration Flow Name"`
	Status                 string `json:"status,omitempty" jsonschema:"Status (e.g. FAILED, COMPLETED, RETRY, ESCALATED, ABANDONED, CANCELED)"`
	CustomStatus           string `json:"customStatus,omitempty" jsonschema:"Custom Status"`
	LogStart               string `json:"logStart,omitempty" jsonschema:"Optional start datetime to filter logs (e.g., '2025-07-02T15:32:24')"`
	LogEnd                 string `json:"logEnd,omitempty" jsonschema:"Optional end datetime to filter logs (e.g., '2025-07-02T15:32:24')"`
	Sender                 string `json:"sender,omitempty" jsonschema:"Sender"`
	Receiver               string `json:"receiver,omitempty" jsonschema:"Receiver"`
	ApplicationMessageType string `json:"applicationMessageType,omitempty" jsonschema:"Application Message Type"`
}

type MessageProcessingLogsOutput struct {
	Results []MessageProcessingLog `json:"results"`
}

type MessageProcessingLogErrorGetInput struct {
	MessageGuid string `json:"messageGuid" jsonschema:"Message GUID of the failed message"`
}

type MessageProcessingLogErrorOutput struct {
	ErrorInformation string `json:"errorInformation"`
}

type MessageProcessingLogAttachmentsGetInput struct {
	MessageGuid string `json:"messageGuid" jsonschema:"Message GUID of the message processing log"`
}

type MessageProcessingLogAttachmentsOutput struct {
	Attachments map[string]string `json:"attachments"`
}

func getMessageProcessingLogsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_message_processing_logs",
		Description: "Get all message processing logs",
	}
}

func searchMessageProcessingLogsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_message_processing_logs",
		Description: "Search message processing logs by integration flow id, messageGuid, correlationId, sender, receiver, application message type, tatus, custom status or a date range (logStart/logEnd). All parameters are optional.",
	}
}

func getMessageProcessingLogErrorTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_message_processing_log_error",
		Description: "Get detailed error information for a specific message processing log by its Message GUID",
	}
}

func getMessageProcessingLogAttachmentsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_message_processing_log_attachments",
		Description: "Get all attachments for a specific message processing log by its Message GUID. Returns a key-value mapping of attachment names to their content.",
	}
}

func getMessageProcessingLogsHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ MessageProcessingLogsGetInput,
) (
	*mcp.CallToolResult,
	MessageProcessingLogsOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool get_message_processing_logs")

	messageProcessingLogs, err := client.MessageProcessingLogs(ctx, "")
	if err != nil {
		return nil, MessageProcessingLogsOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("message processing logs found: %d", len(messageProcessingLogs)))

	results := convert(messageProcessingLogs, convertMessageProcessingLog)

	return nil, MessageProcessingLogsOutput{Results: results}, nil
}

func GetMessageProcessingLogAttachmentsHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input MessageProcessingLogAttachmentsGetInput,
) (
	*mcp.CallToolResult,
	MessageProcessingLogAttachmentsOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool get_message_processing_log_attachments for message GUID: %s", input.MessageGuid))

	attachmentsList, err := client.MessageProcessingLogAttachments(ctx, input.MessageGuid)
	if err != nil {
		return nil, MessageProcessingLogAttachmentsOutput{}, err
	}

	attachmentsContent := make(map[string]string)
	for _, att := range attachmentsList {
		content, err := client.MessageProcessingLogAttachmentContent(ctx, att.Id)
		if err == nil {
			name := att.Name
			// Evitar sobreescribir si dos adjuntos tienen el mismo nombre
			if _, exists := attachmentsContent[name]; exists {
				name = fmt.Sprintf("%s_%s", name, att.Id)
			}
			attachmentsContent[name] = content
		}
	}

	return nil, MessageProcessingLogAttachmentsOutput{Attachments: attachmentsContent}, nil
}

func GetMessageProcessingLogErrorHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input MessageProcessingLogErrorGetInput,
) (
	*mcp.CallToolResult,
	MessageProcessingLogErrorOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool get_message_processing_log_error for message GUID: %s", input.MessageGuid))

	errorInfo, err := client.MessageProcessingLogError(ctx, input.MessageGuid)
	if err != nil {
		return nil, MessageProcessingLogErrorOutput{}, err
	}

	logger.GetInstance().Debug("error information retrieved successfully")

	return nil, MessageProcessingLogErrorOutput{ErrorInformation: errorInfo}, nil
}

func SearchMessageProcessingLogsHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input MessageProcessingLogsSearchInput,
) (

	*mcp.CallToolResult,
	MessageProcessingLogsOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool search_message_processing_logs")

	var odataFilters []string
	if input.CorrelationId != "" {
		odataFilters = append(odataFilters, fmt.Sprintf("CorrelationId eq '%s'", strings.ReplaceAll(input.CorrelationId, "'", "''")))
	}
	if input.MessageGuid != "" {
		odataFilters = append(odataFilters, fmt.Sprintf("MessageGuid eq '%s'", strings.ReplaceAll(input.MessageGuid, "'", "''")))
	}
	if input.LogStart != "" {
		odataFilters = append(odataFilters, fmt.Sprintf("LogStart ge datetime'%s'", input.LogStart))
	}
	if input.LogEnd != "" {
		odataFilters = append(odataFilters, fmt.Sprintf("LogEnd le datetime'%s'", input.LogEnd))
	}
	if input.Status != "" {
		odataFilters = append(odataFilters, fmt.Sprintf("Status eq '%s'", strings.ReplaceAll(input.Status, "'", "''")))
	}
	if input.CustomStatus != "" {
		odataFilters = append(odataFilters, fmt.Sprintf("CustomStatus eq '%s'", strings.ReplaceAll(input.CustomStatus, "'", "''")))
	}
	if input.IntegrationFlowId != "" {
		odataFilters = append(odataFilters, fmt.Sprintf("substringof('%s', IntegrationFlowName)", strings.ReplaceAll(input.IntegrationFlowId, "'", "''")))
	}

	filterQuery := strings.Join(odataFilters, " and ")
	logger.GetInstance().Debug(fmt.Sprintf("filter query: %s", filterQuery))
	messageProcessingLogs, err := client.MessageProcessingLogs(ctx, filterQuery)
	if err != nil {
		return nil, MessageProcessingLogsOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("message processing logs found: %d", len(messageProcessingLogs)))

	results := convert(messageProcessingLogs, convertMessageProcessingLog)

	return nil, MessageProcessingLogsOutput{Results: results}, nil
}
