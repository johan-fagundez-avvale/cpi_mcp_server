package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type DeployScriptCollectionArtifactInput struct {
	ID      string `json:"id" jsonschema:"ID of the script collection artifact to deploy."`
	Version string `json:"version" jsonschema:"Version of the script collection artifact to deploy. Defaults to 'active'. Can be 'active' or a specific version like '1.0.5'."`
}

type DeployScriptCollectionArtifactOutput struct {
	Message string `json:"message"`
}

func deployScriptCollectionArtifactTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "deploy_script_collection_artifact",
		Description: "Deploy a script collection artifact by its ID and version.",
	}
}

func deployScriptCollectionArtifactHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input DeployScriptCollectionArtifactInput,
) (
	*mcp.CallToolResult,
	DeployScriptCollectionArtifactOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool deploy_script_collection_artifact for ID: %s, Version: %s", input.ID, input.Version))

	version := input.Version
	if version == "" {
		version = "active"
	}

	err := client.DeployScriptCollectionDesigntimeArtifact(ctx, input.ID, version)
	if err != nil {
		return nil, DeployScriptCollectionArtifactOutput{}, err
	}

	output := DeployScriptCollectionArtifactOutput{
		Message: fmt.Sprintf("Deployment of script collection '%s' (version: %s) initiated successfully.", input.ID, version),
	}

	return nil, output, nil
}
