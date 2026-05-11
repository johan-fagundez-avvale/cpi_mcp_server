package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type UpdateIntegrationArtifactResourceInput struct {
	ID           string `json:"id" jsonschema:"ID of the integration artifact."`
	Version      string `json:"version" jsonschema:"Version of the integration artifact. Defaults to 'active'."`
	Name         string `json:"name" jsonschema:"Name of the resource to update (e.g. 'script1.groovy')."`
	ResourceType string `json:"resourceType" jsonschema:"Type of the resource (e.g. 'groovy', 'xslt', 'js')."`
	Content      string `json:"content" jsonschema:"The raw text content to update the resource with. It will be automatically base64 encoded."`
}

type UpdateIntegrationArtifactResourceOutput struct {
	Message string `json:"message"`
}

func updateIntegrationArtifactResourceTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "update_integration_artifact_resource",
		Description: "Update a specific resource (like a Groovy script, XSLT, or JS) of an integration flow. Provide the raw content; the tool will encode it.",
	}
}

func UpdateIntegrationArtifactResourceHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input UpdateIntegrationArtifactResourceInput,
) (
	*mcp.CallToolResult,
	UpdateIntegrationArtifactResourceOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool update_integration_artifact_resource for ID: %s, Resource: %s", input.ID, input.Name))

	version := input.Version
	if version == "" {
		version = "active"
	}

	err := client.UpdateIntegrationDesigntimeArtifactResource(ctx, input.ID, version, input.Name, input.ResourceType, input.Content)
	if err != nil {
		return nil, UpdateIntegrationArtifactResourceOutput{}, err
	}

	output := UpdateIntegrationArtifactResourceOutput{
		Message: fmt.Sprintf("Resource '%s' of type '%s' for integration flow '%s' (version: %s) updated successfully.", input.Name, input.ResourceType, input.ID, version),
	}

	return nil, output, nil
}
