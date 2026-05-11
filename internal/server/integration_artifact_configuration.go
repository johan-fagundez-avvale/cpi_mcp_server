package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

// GetIntegrationArtifactConfigurationInput defines the input for the tool.
type GetIntegrationArtifactConfigurationInput struct {
	ID      string `json:"id" jsonschema:"ID of the integration artifact."`
	Version string `json:"version" jsonschema:"Version of the integration artifact. Defaults to 'active'. Can be 'active' or a specific version like '1.0.5'."`
}

// GetIntegrationArtifactConfigurationOutput defines the output for the tool.
type GetIntegrationArtifactConfigurationOutput struct {
	Results []ConfigurationParameter `json:"results"`
}

func getIntegrationArtifactConfigurationTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_integration_artifact_configuration",
		Description: "Get the configuration parameters for a specific integration artifact by its ID and version.",
	}
}

func GetIntegrationArtifactConfigurationHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input GetIntegrationArtifactConfigurationInput,
) (
	*mcp.CallToolResult,
	GetIntegrationArtifactConfigurationOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool get_integration_artifact_configuration for ID: %s, Version: %s", input.ID, input.Version))

	version := input.Version
	if version == "" {
		version = "active"
	}

	configs, err := client.GetIntegrationArtifactConfigurations(ctx, input.ID, version)
	if err != nil {
		return nil, GetIntegrationArtifactConfigurationOutput{}, err
	}

	results := convert(configs, convertConfigurationParameter)

	logger.GetInstance().Debug(fmt.Sprintf("found %d configuration parameters for artifact %s", len(results), input.ID))

	return nil, GetIntegrationArtifactConfigurationOutput{Results: results}, nil
}
