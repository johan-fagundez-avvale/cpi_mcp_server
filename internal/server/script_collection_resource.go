package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type UpdateScriptCollectionResourceInput struct {
	ID           string `json:"id" jsonschema:"ID of the script collection artifact."`
	Version      string `json:"version" jsonschema:"Version of the script collection artifact. Defaults to 'active'."`
	Name         string `json:"name" jsonschema:"Name of the resource to update (e.g. 'script1.groovy')."`
	ResourceType string `json:"resourceType" jsonschema:"Type of the resource (e.g. 'groovy', 'js')."`
	Content      string `json:"content" jsonschema:"The raw text content to update the resource with. It will be automatically base64 encoded."`
}

type UpdateScriptCollectionResourceOutput struct {
	Message string `json:"message"`
}

func updateScriptCollectionResourceTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "update_script_collection_resource",
		Description: "Update a specific resource (like a Groovy or JS script) of a script collection. Provide the raw content; the tool will encode it.",
	}
}

func UpdateScriptCollectionResourceHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input UpdateScriptCollectionResourceInput,
) (
	*mcp.CallToolResult,
	UpdateScriptCollectionResourceOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool update_script_collection_resource for ID: %s, Resource: %s", input.ID, input.Name))

	version := input.Version
	if version == "" {
		version = "active"
	}

	err := client.UpdateScriptCollectionDesigntimeArtifactResource(ctx, input.ID, version, input.Name, input.ResourceType, input.Content)
	if err != nil {
		return nil, UpdateScriptCollectionResourceOutput{}, err
	}

	output := UpdateScriptCollectionResourceOutput{
		Message: fmt.Sprintf("Resource '%s' of type '%s' for script collection '%s' (version: %s) updated successfully.", input.Name, input.ResourceType, input.ID, version),
	}

	return nil, output, nil
}
