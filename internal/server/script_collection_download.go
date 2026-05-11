package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

// GetScriptCollectionDetailsInput defines the input for the tool.
type GetScriptCollectionDetailsInput struct {
	ID      string `json:"id" jsonschema:"ID of the script collection artifact."`
	Version string `json:"version" jsonschema:"Version of the script collection artifact. Defaults to 'active'."`
}

// GetScriptCollectionDetailsOutput defines the output for the tool.
type GetScriptCollectionDetailsOutput struct {
	Files map[string]string `json:"files"`
}

func getScriptCollectionDetailsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_script_collection_details",
		Description: "Downloads a script collection artifact, extracts its scripts in memory, and returns their content as a JSON object.",
	}
}

func GetScriptCollectionDetailsHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input GetScriptCollectionDetailsInput,
) (
	*mcp.CallToolResult,
	GetScriptCollectionDetailsOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool get_script_collection_details for ID: %s, Version: %s", input.ID, input.Version))

	version := input.Version
	if version == "" {
		version = "active"
	}

	files, err := client.DownloadScriptCollectionArtifact(ctx, input.ID, version)
	if err != nil {
		return nil, GetScriptCollectionDetailsOutput{}, err
	}

	output := GetScriptCollectionDetailsOutput{
		Files: files,
	}

	return nil, output, nil
}
