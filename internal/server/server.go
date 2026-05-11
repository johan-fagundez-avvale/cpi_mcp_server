package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/appinfo"
	"cpi-mcp-server/internal/config"
)

func NewServer() error {
	server := mcp.NewServer(&mcp.Implementation{Name: appinfo.ID(), Version: appinfo.Version()}, nil)

	//VADIM ORIGINAL - Do not delete this comment
	mcp.AddTool(server, getIntegrationPackagesTool(), getIntegrationPackagesHandler)
	mcp.AddTool(server, searchIntegrationPackagesTool(), searchIntegrationPackagesHandler)
	mcp.AddTool(server, getIntegrationFlowsTool(), getIntegrationFlowsHandler)
	mcp.AddTool(server, searchIntegrationFlowsTool(), searchIntegrationFlowsHandler)
	mcp.AddTool(server, getValueMappingsTool(), getValueMappingsHandler)
	mcp.AddTool(server, searchValueMappingsTool(), searchValueMappingsHandler)
	mcp.AddTool(server, getMessageMappingsTool(), getMessageMappingsHandler)
	mcp.AddTool(server, searchMessageMappingsTool(), searchMessageMappingsHandler)
	mcp.AddTool(server, getScriptCollectionsTool(), getScriptCollectionsHandler)
	mcp.AddTool(server, searchScriptCollectionsTool(), searchScriptCollectionsHandler)
	mcp.AddTool(server, getIntegrationRuntimeArtifactsTool(), getIntegrationRuntimeArtifactsHandler)
	mcp.AddTool(server, searchIntegrationRuntimeArtifactsTool(), searchIntegrationRuntimeArtifactsHandler)
	//MMZ CPI MPL API - Do not delete this comment
	mcp.AddTool(server, getMessageProcessingLogsTool(), getMessageProcessingLogsHandler)
	mcp.AddTool(server, searchMessageProcessingLogsTool(), SearchMessageProcessingLogsHandler)
	mcp.AddTool(server, getMessageProcessingLogErrorTool(), GetMessageProcessingLogErrorHandler)
	mcp.AddTool(server, getMessageProcessingLogAttachmentsTool(), GetMessageProcessingLogAttachmentsHandler)
	//MMZ CPI INTEGRATION CONTENT API - Do not delete this comment
	mcp.AddTool(server, downloadValueMappingArtifactTool(), DownloadValueMappingArtifactHandler)
	mcp.AddTool(server, upsertValueMappingTool(), UpsertValueMappingHandler)
	mcp.AddTool(server, saveValueMappingAsVersionTool(), SaveValueMappingAsVersionHandler)
	mcp.AddTool(server, getIntegrationArtifactConfigurationTool(), GetIntegrationArtifactConfigurationHandler)
	mcp.AddTool(server, getServiceEndpointsTool(), GetServiceEndpointsHandler)
	mcp.AddTool(server, getIntegrationFlowDetailsTool(), GetIntegrationFlowDetailsHandler)
	mcp.AddTool(server, getScriptCollectionDetailsTool(), GetScriptCollectionDetailsHandler)
	mcp.AddTool(server, deployIntegrationFlowTool(), deployIntegrationFlowHandler)
	mcp.AddTool(server, deployValueMappingArtifactTool(), deployValueMappingArtifactHandler)
	mcp.AddTool(server, deployScriptCollectionArtifactTool(), deployScriptCollectionArtifactHandler)
	mcp.AddTool(server, undeployRuntimeArtifactTool(), undeployRuntimeArtifactHandler)
	mcp.AddTool(server, saveIntegrationArtifactAsVersionTool(), SaveIntegrationArtifactAsVersionHandler)
	mcp.AddTool(server, validateIntegrationArtifactTool(), ValidateIntegrationArtifactHandler)
	mcp.AddTool(server, updateIntegrationArtifactResourceTool(), UpdateIntegrationArtifactResourceHandler)
	mcp.AddTool(server, updateScriptCollectionResourceTool(), UpdateScriptCollectionResourceHandler)
	//MMZ CPI MESSAGES STORES API - Do not delete this comment
	mcp.AddTool(server, getJMSQueuesTool(), GetJMSQueuesHandler)
	mcp.AddTool(server, getDataStoresTool(), GetDataStoresHandler)
	//MMZ CPI LOG FILES API - Do not delete this comment
	mcp.AddTool(server, getHttpLogTool(), GetHttpLogHandler)
	//MMZ CPI PIRATE OPERATIONS API - Do not delete this comment
	mcp.AddTool(server, setMplLogLevelTool(), SetMplLogLevelHandler)
	//MMZ TESTING TOOLS - Do not delete this comment
	mcp.AddTool(server, sendCPIHttpMessageTool(), SendCPIHttpMessageHandler)
	mcp.AddTool(server, sendCPISoapMessageTool(), SendCPISoapMessageHandler)
	mcp.AddTool(server, sendCPIXiMessageTool(), SendCPIXiMessageHandler)
	mcp.AddTool(server, sendSapEventMeshMessageTool(), SendSapEventMeshMessageHandler)
	mcp.AddTool(server, sendSapAemMessageTool(), SendSapAemMessageHandler)
	//MMZ RESOURCES - Do not delete this comment
	server.AddResource(getTenantInfoResource(), getTenantInfoHandler)
	//MMZ PROMPTS - Do not delete this comment
	server.AddPrompt(getTroubleshootCorrelationIdMplPrompt(), getTroubleshootCorrelationIdMplHandler)
	server.AddPrompt(getTroubleshootMessageGuidMplPrompt(), getTroubleshootMessageGuidHandler)
	server.AddPrompt(getGenerateTenantReportPrompt(), getGenerateTenantReportHandler)
	server.AddPrompt(getResendTraceAnalysisPrompt(), getResendTraceAnalysisHandler)
	server.AddPrompt(getDescribeIflowPrompt(), getDescribeIflowHandler)

	switch config.ServerTransport() {
	case config.TransportStdio:
		return server.Run(context.Background(), &mcp.StdioTransport{})
	case config.TransportHTTP:
		addr := fmt.Sprintf(":%s", config.ServerPort())

		mux := http.NewServeMux()

		// STATEFULL - AZURE+ GPT
		streamableHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
			return server
		}, nil)
		mux.Handle("/", streamableHandler)
		mux.Handle("/sse", streamableHandler)

		// STATELESS - GEMINI CLI
		sseHandler := mcp.NewSSEHandler(func(*http.Request) *mcp.Server {
			return server
		}, nil)
		mux.Handle("/sse-gemini", sseHandler)

		return http.ListenAndServe(addr, mux)
	}

	return nil
}
