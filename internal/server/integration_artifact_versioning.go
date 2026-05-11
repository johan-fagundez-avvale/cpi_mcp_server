package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type SaveIntegrationArtifactAsVersionInput struct {
	ID            string `json:"id" jsonschema:"ID of the integration artifact to update."`
	SaveAsVersion string `json:"saveAsVersion" jsonschema:"New version of the integration artifact. For example, '1.0.5'."`
}

type SaveIntegrationArtifactAsVersionOutput struct {
	Message string `json:"message"`
}

func saveIntegrationArtifactAsVersionTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "save_integration_artifact_as_version",
		Description: "Update an integration artifact with a new specified version.",
	}
}

func SaveIntegrationArtifactAsVersionHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input SaveIntegrationArtifactAsVersionInput,
) (
	*mcp.CallToolResult,
	SaveIntegrationArtifactAsVersionOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool save_integration_artifact_as_version for ID: %s, SaveAsVersion: %s", input.ID, input.SaveAsVersion))

	err := client.SaveIntegrationDesigntimeArtifactAsVersion(ctx, input.ID, input.SaveAsVersion)
	if err != nil {
		return nil, SaveIntegrationArtifactAsVersionOutput{}, err
	}

	output := SaveIntegrationArtifactAsVersionOutput{
		Message: fmt.Sprintf("Artifact '%s' successfully saved as version '%s'.", input.ID, input.SaveAsVersion),
	}

	return nil, output, nil
}
