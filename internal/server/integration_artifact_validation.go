package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type ValidateIntegrationArtifactInput struct {
	ID      string `json:"id" jsonschema:"ID of the integration artifact to validate."`
	Version string `json:"version" jsonschema:"Version of the integration artifact to validate. Defaults to 'active'."`
}

type ValidateIntegrationArtifactOutput struct {
	Message string `json:"message"`
}

func validateIntegrationArtifactTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "validate_integration_artifact",
		Description: "Validate an integration flow. Check for design time errors and potential issues before deployment.",
	}
}

func ValidateIntegrationArtifactHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input ValidateIntegrationArtifactInput,
) (
	*mcp.CallToolResult,
	ValidateIntegrationArtifactOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool validate_integration_artifact for ID: %s, Version: %s", input.ID, input.Version))

	version := input.Version
	if version == "" {
		version = "active"
	}

	response, err := client.ValidateIntegrationDesigntimeArtifact(ctx, input.ID, version)
	if err != nil {
		return nil, ValidateIntegrationArtifactOutput{}, err
	}

	output := ValidateIntegrationArtifactOutput{
		Message: fmt.Sprintf("Validation for artifact '%s' (version: %s) finished.\nResponse: %s", input.ID, version, response),
	}

	return nil, output, nil
}
