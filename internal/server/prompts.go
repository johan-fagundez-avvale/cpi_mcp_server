package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/util/logger"
)

func getTroubleshootCorrelationIdMplPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "troubleshoot_cpi_correlation_id_error",
		Description: "A guided prompt to help debug a specific Integration Flow error using its Correlation ID.",
		Arguments: []*mcp.PromptArgument{
			{
				Name:        "correlation_id",
				Description: "Correlation ID from the Message Processing Log",
				Required:    true,
			},
			{
				Name:        "language",
				Description: "Language for the response (e.g. EN, ES). Defaults to EN.",
				Required:    false,
			},
		},
	}
}

func getTroubleshootCorrelationIdMplHandler(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	correlationID, ok := req.Params.Arguments["correlation_id"]
	if !ok {
		return nil, fmt.Errorf("missing required argument 'correlation_id'")
	}

	language, ok := req.Params.Arguments["language"]
	if !ok || language == "" {
		language = "EN"
	}

	logger.GetInstance().Debug(fmt.Sprintf("Generating prompt troubleshoot_cpi_correlation_id_error for ID: %s", correlationID))

	return &mcp.GetPromptResult{
		Description: "Troubleshooting steps for Correlation ID: " + correlationID,
		Messages: []*mcp.PromptMessage{
			{
				Role: "user",
				Content: &mcp.TextContent{
					Text: fmt.Sprintf(`I am seeing an error in SAP Cloud Integration with Correlation ID: %s. 
You are troubleshooting SAP Cloud Integration issues.
You MUST follow these steps in order using available tools:

1. Retrieve message processing logs for the correlation ID: %s.
2. Check the message processing log status and stack trace for all correlated messages.
3. Inspect attachments are present.
4. Analyze the related integration flows design and purpose.
5. Review value mappings and scripts if relevant.
6. Provide a root cause analysis and suggest fixes.

Do not skip steps.

CRITICAL: You must generate your final response in the following language: %s.

Start your response with: [MCP getTroubleshootCorrelationIdMplHandler ACTIVE]`, correlationID, correlationID, language),
				},
			},
		},
	}, nil
}
func getTroubleshootMessageGuidMplPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "troubleshoot_cpi_message_guid_error",
		Description: "A guided prompt to help debug a specific Integration Flow error using its Message GUID.",
		Arguments: []*mcp.PromptArgument{
			{
				Name:        "message_guid",
				Description: "MessageGuid / MessageID from the Message Processing Log",
				Required:    true,
			},
			{
				Name:        "language",
				Description: "Language for the response (e.g. EN, ES). Defaults to EN.",
				Required:    false,
			},
		},
	}
}

func getTroubleshootMessageGuidHandler(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	messageGuid, ok := req.Params.Arguments["message_guid"]
	if !ok {
		return nil, fmt.Errorf("missing required argument 'message_guid'")
	}

	language, ok := req.Params.Arguments["language"]
	if !ok || language == "" {
		language = "EN"
	}

	logger.GetInstance().Debug(fmt.Sprintf("Generating prompt troubleshoot_cpi_message_guid_error for ID: %s", messageGuid))

	return &mcp.GetPromptResult{
		Description: "Troubleshooting steps for MessageGuid: " + messageGuid,
		Messages: []*mcp.PromptMessage{
			{
				Role: "user",
				Content: &mcp.TextContent{
					Text: fmt.Sprintf(`I am seeing an error in SAP Cloud Integration with MessageGuid: %s. 
You are troubleshooting SAP Cloud Integration issues.
You MUST follow these steps in order using available tools:

1. Retrieve message processing logs for the MessageGuid: %s and get the CorrelationId.
2. Retrieve message processing logs for the CorrelationId.
3. Check the message processing log status and stack trace for all correlated messages.
4. Inspect attachments are present.
5. Analyze the related integration flows design and purpose.
6. Review value mappings and scripts if relevant.
7. Provide a root cause analysis and suggest fixes.

Do not skip steps.

CRITICAL: You must generate your final response in the following language: %s.

Start your response with: [MCP getTroubleshootMessageGuidHandler ACTIVE]`, messageGuid, messageGuid, language),
				},
			},
		},
	}, nil
}
func getGenerateTenantReportPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "generate_cpi_tenant_report",
		Description: "Generates a comprehensive SAP Cloud Integration tenant report covering messages, JMS, DataStores, and HTTP logs.",
		Arguments: []*mcp.PromptArgument{
			{
				Name:        "from_date",
				Description: "Optional start date for the report (YYYY-MM-DD). Defaults to the last 24 hours.",
				Required:    false,
			},
			{
				Name:        "to_date",
				Description: "Optional end date for the report (YYYY-MM-DD). Defaults to the last 24 hours.",
				Required:    false,
			},
			{
				Name:        "language",
				Description: "Language for the response (e.g. EN, ES). Defaults to EN.",
				Required:    false,
			},
		},
	}
}

func getGenerateTenantReportHandler(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	fromDate, _ := req.Params.Arguments["from_date"]
	toDate, _ := req.Params.Arguments["to_date"]

	language, ok := req.Params.Arguments["language"]
	if !ok || language == "" {
		language = "EN"
	}

	logger.GetInstance().Debug(fmt.Sprintf("Generating detailed prompt generate_cpi_tenant_report | From: %s, To: %s", fromDate, toDate))

	return &mcp.GetPromptResult{
		Description: "Detailed Reporting steps for CPI Tenant",
		Messages: []*mcp.PromptMessage{
			{
				Role: "user",
				Content: &mcp.TextContent{
					Text: fmt.Sprintf(`You are an expert SAP Cloud Integration Architect. Your mission is to generate a comprehensive Tenant Status Report. 
Please follow these steps exactly using the available tools:

1. TENANT OVERVIEW:
   - Read 'cpi://tenant-info' to get the base URL, environment, description and tenant name.

2. MESSAGE PROCESSING ANALYSIS:
   - Use 'search_message_processing_logs' with date filters (from: "%s", to: "%s"). 
   - Report the TOTAL number of messages processed.
   - Create a CLASSIFICATION table showing the count of messages grouped in 6 columns: IflowId, SAPSender, SAPReceiver, Status, CustomStatus, Count.
   - For interfaces with FAILED status, use 'get_message_processing_log_error' to analyze the error types and report the number of occurrences of each specific error message/type.

3. JMS QUEUES REPORT:
   - Use 'get_jms_queues' to list all queues.
   - Report on the number of messages, queue states, and highlight any queues near capacity or in a problematic state.

4. DATASTORE REPORT:
   - Use 'get_datastores' to retrieve all information.
   - Summarize the total messages in DataStores and explicitly list any DataStores containing OVERDUE messages.

5. HTTP LOG ANOMALY DETECTION:
   - Use 'get_http_log' for the date range: %s to %s.
   - Scan the content for anomalies such as high latency patterns, frequent 4xx/5xx status codes, or unusual client IP activity.

6. FINAL RECOMMENDATIONS:
   - Based on the data gathered, provide professional recommendations for maintenance or optimization.

Do not skip steps. Your final output must be a clean, professional Markdown document.

CRITICAL: You must generate your final response in the following language: %s.

Start your response with: [MCP getGenerateTenantReportHandler ACTIVE]`, fromDate, toDate, fromDate, toDate, language),
				},
			},
		},
	}, nil
}

func getResendTraceAnalysisPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "resend_cpi_message_trace_analysis",
		Description: "A guided prompt to resend a message to a CPI artifact with TRACE log level enabled. It only requires a MessageGuid or CorrelationId to start.",
		Arguments: []*mcp.PromptArgument{
			{
				Name:        "message_guid",
				Description: "The original Message GUID to replicate",
				Required:    false,
			},
			{
				Name:        "correlation_id",
				Description: "The original Correlation ID to replicate",
				Required:    false,
			},
			{
				Name:        "language",
				Description: "Language for the response (e.g. EN, ES). Defaults to EN.",
				Required:    false,
			},
		},
	}
}

func getResendTraceAnalysisHandler(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	messageGuid, _ := req.Params.Arguments["message_guid"]
	correlationID, _ := req.Params.Arguments["correlation_id"]

	language, ok := req.Params.Arguments["language"]
	if !ok || language == "" {
		language = "EN"
	}

	logger.GetInstance().Debug("Generating deep-chain prompt resend_cpi_message_trace_analysis")

	return &mcp.GetPromptResult{
		Description: "Deep Chain Resend and Trace analysis",
		Messages: []*mcp.PromptMessage{
			{
				Role: "user",
				Content: &mcp.TextContent{
					Text: fmt.Sprintf(`I want to perform a deep-chain analysis and re-execution of a process in CPI using TRACE mode.
Initial Identification: MessageGuid='%s', CorrelationId='%s'

You MUST follow these strategic steps:

1. CHAIN RECONNAISSANCE:
   - Identify the 'CorrelationId' if only a 'MessageGuid' was provided.
   - List ALL related messages in the chain using the 'CorrelationId'.
   - Determine the hierarchy: Which message started the chain and through which entry point? (HTTP, SOAP, XI, Queue, etc.)

2. CROSS-MESSAGE PAYLOAD RECOVERY:
   - Search the attachments of ALL messages in the identified chain.
   - Recover the original payload that triggered the entire process (check for attachments like 'IncomingPayload', 'Payload', 'Body' ...).
   - Identify the necessary headers and context to replicate the initial call.

3. ENTRY POINT LOCALIZATION:
   - For the FIRST iFlow in the chain, find its deployment status and service endpoints.
   - Identify the exact Path, Queue name, or Topic required to re-trigger the process from the start.

4. TRACE ACTIVATION:
   - Use 'set_mpl_log_level' to set 'TRACE' for the iFlow(s) you are about to test.

5. ACTIVE RE-EXECUTION:
   - Select the correct 'send_cpi_*_message' tool (or Event Mesh/AEM tool) to inject the recovered payload into the starting point. Pass the FULL path.
   - Monitor the NEW chain using the returned identifiers.
   - Analyze the new traces to provide a definitive diagnosis of the entire process flow.

CRITICAL: You must generate your final response in the following language: %s.

Start your response with: [MCP getResendTraceAnalysisHandler ACTIVE]`, messageGuid, correlationID, language),
				},
			},
		},
	}, nil
}

func getDescribeIflowPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "describe_cpi_iflow",
		Description: "A guided prompt to extract and summarize the architecture, configuration, and endpoints of a specific Integration Flow.",
		Arguments: []*mcp.PromptArgument{
			{
				Name:        "iflow_id",
				Description: "The ID of the Integration Flow",
				Required:    true,
			},
			{
				Name:        "language",
				Description: "Language for the response (e.g. EN, ES). Defaults to EN.",
				Required:    false,
			},
		},
	}
}

func getDescribeIflowHandler(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	iflowID, ok := req.Params.Arguments["iflow_id"]
	if !ok {
		return nil, fmt.Errorf("missing required argument 'iflow_id'")
	}

	language, ok := req.Params.Arguments["language"]
	if !ok || language == "" {
		language = "EN"
	}

	logger.GetInstance().Debug(fmt.Sprintf("Generating prompt describe_cpi_iflow for ID: %s", iflowID))

	return &mcp.GetPromptResult{
		Description: "Description and analysis of Integration Flow: " + iflowID,
		Messages: []*mcp.PromptMessage{
			{
				Role: "user",
				Content: &mcp.TextContent{
					Text: fmt.Sprintf(`I need a comprehensive description and architectural summary of the SAP Cloud Integration flow with ID: %s.
You MUST follow these steps in order using available tools:

1. Use 'get_integration_flow_details' to retrieve the integration flow configuration and metadata.
2. Use 'get_service_endpoints' to identify active endpoints or 'search_integration_runtime_artifacts' to identify runtime status associated with this integration flow.
3. Analyze the available configurations, resources, and connections.
4. Provide a clear, professional summary of the integration flow's purpose, design, and entry points.

Do not skip steps. Your final output must be a clean, professional Markdown document.

CRITICAL: You must generate your final response in the following language: %s.

Start your response with: [MCP getDescribeIflowHandler ACTIVE]`, iflowID, language),
				},
			},
		},
	}, nil
}
