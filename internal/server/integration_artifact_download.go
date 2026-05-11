package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

// GetIntegrationFlowDetailsInput defines the input for the tool.
type GetIntegrationFlowDetailsInput struct {
	ID      string `json:"id" jsonschema:"ID of the integration flow artifact."`
	Version string `json:"version" jsonschema:"Version of the integration flow artifact. Defaults to 'active'."`
}

// GetIntegrationFlowDetailsOutput defines the output for the tool.
type GetIntegrationFlowDetailsOutput struct {
	Files map[string]string `json:"files"`
}

func getIntegrationFlowDetailsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_integration_flow_details",
		Description: "Downloads an integration flow artifact, extracts its files (BPMN model, scripts, resources) in memory, and returns their content as a JSON object.",
	}
}

func GetIntegrationFlowDetailsHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input GetIntegrationFlowDetailsInput,
) (
	*mcp.CallToolResult,
	GetIntegrationFlowDetailsOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool get_integration_flow_details for ID: %s, Version: %s", input.ID, input.Version))

	version := input.Version
	if version == "" {
		version = "active"
	}

	files, err := client.DownloadIntegrationFlowArtifact(ctx, input.ID, version)
	if err != nil {
		return nil, GetIntegrationFlowDetailsOutput{}, err
	}

	output := GetIntegrationFlowDetailsOutput{
		Files: files,
	}

	return nil, output, nil
}
