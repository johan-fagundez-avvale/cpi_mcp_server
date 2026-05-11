package server

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type IntegrationRuntimeArtifactsGetInput struct{}

type IntegrationRuntimeArtifactsSearchInput struct {
	ID      string `json:"id,omitempty" jsonschema:"Integration runtime artifact ID"`
	Version string `json:"version,omitempty" jsonschema:"Version"`
	Name    string `json:"name,omitempty" jsonschema:"Name"`
	Typ     string `json:"type,omitempty" jsonschema:"Type"`
	Status  string `json:"status,omitempty" jsonschema:"Status"`
}

type IntegrationRuntimeArtifactsOutput struct {
	Results []IntegrationRuntimeArtifact `json:"results"`
}

func getIntegrationRuntimeArtifactsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_integration_runtime_artifacts",
		Description: "Get all integration runtime artifacts",
	}
}

func searchIntegrationRuntimeArtifactsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_integration_runtime_artifacts",
		Description: "Search integration runtime artifacts (iflows ...) filtering by ID, Version, Type (INTEGRATION_FLOW, SCRIPT_COLLECTION, VALUE_MAPPING, MESSAGE_MAPPING,ODATA_SERVICE, REST_API_PROVIDER, SOAP_API_PROVIDER, JDBC_DRIVER) or Status (STARTED, ERROR). Use this tool to detect artifacts deployed in the system with status ERROR. Filter is optional",
	}
}

func getIntegrationRuntimeArtifactsHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ IntegrationRuntimeArtifactsGetInput,
) (
	*mcp.CallToolResult,
	IntegrationRuntimeArtifactsOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool get_integration_runtime_artifacts")

	integrationRuntimeArtifacts, err := client.IntegrationRuntimeArtifacts(ctx, "")
	if err != nil {
		return nil, IntegrationRuntimeArtifactsOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("integration runtime artifacts found: %d", len(integrationRuntimeArtifacts)))

	results := convert(integrationRuntimeArtifacts, convertIntegrationRuntimeArtifact)

	return nil, IntegrationRuntimeArtifactsOutput{Results: results}, nil
}

func searchIntegrationRuntimeArtifactsHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input IntegrationRuntimeArtifactsSearchInput,
) (
	*mcp.CallToolResult,
	IntegrationRuntimeArtifactsOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool search_integration_runtime_artifacts")

	var filters []string
	if input.ID != "" {
		filters = append(filters, fmt.Sprintf("Id eq '%s'", strings.ReplaceAll(input.ID, "'", "''")))
	}
	if input.Version != "" {
		filters = append(filters, fmt.Sprintf("Version eq '%s'", strings.ReplaceAll(input.Version, "'", "''")))
	}
	if input.Typ != "" {
		filters = append(filters, fmt.Sprintf("Type eq '%s'", strings.ReplaceAll(input.Typ, "'", "''")))
	}
	if input.Status != "" {
		filters = append(filters, fmt.Sprintf("Status eq '%s'", strings.ReplaceAll(input.Status, "'", "''")))
	}

	if filters != nil {
		logger.GetInstance().Debug(fmt.Sprintf("Filter for integration runtime artifacts: %s", strings.Join(filters, " and ")))
	}

	integrationRuntimeArtifacts, err := client.IntegrationRuntimeArtifacts(ctx, strings.Join(filters, " and "))
	if err != nil {
		return nil, IntegrationRuntimeArtifactsOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("integration runtime artifacts found: %d", len(integrationRuntimeArtifacts)))

	results := convert(integrationRuntimeArtifacts, convertIntegrationRuntimeArtifact)

	return nil, IntegrationRuntimeArtifactsOutput{Results: results}, nil
}
