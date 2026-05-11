package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

// DeployIntegrationFlowInput defines the input for deploying an integration flow.
type DeployIntegrationFlowInput struct {
	ID      string `json:"id" jsonschema:"ID of the integration flow to deploy."`
	Version string `json:"version" jsonschema:"Version of the integration flow to deploy. Can be 'active' or a specific version like '1.0.5'."`
}

// DeployIntegrationFlowOutput defines the output for deploying an integration flow.
type DeployIntegrationFlowOutput struct {
	Message string `json:"message"`
}

// UndeployRuntimeArtifactInput defines the input for undeploying a runtime artifact.
type SaveIntegrationFlowAsVersionInput struct {
	ID          string `json:"id" jsonschema:"ID of the integration flow to save as new version."`
	SaveAsVersion string `json:"saveAsVersion" jsonschema:"New version for the integration flow, e.g. '1.0.5'."`
}

// SaveIntegrationFlowAsVersionOutput defines the output for saving an artifact as a new version.
type SaveIntegrationFlowAsVersionOutput struct {
	Message string `json:"message"`
}

// UndeployRuntimeArtifactInput defines the input for undeploying a runtime artifact.
type UndeployRuntimeArtifactInput struct {
	ID string `json:"id" jsonschema:"ID of the deployed integration artifact to undeploy."`
}

// UndeployRuntimeArtifactOutput defines the output for undeploying a runtime artifact.
type UndeployRuntimeArtifactOutput struct {
	Message string `json:"message"`
}

func deployIntegrationFlowTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "deploy_integration_flow",
		Description: "Deploy an integration flow by its ID and version.",
	}
}

func undeployRuntimeArtifactTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "undeploy_runtime_artifact",
		Description: "Undeploy a deployed runtime artifact by its ID.",
	}
}

func saveIntegrationFlowAsVersionTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "save_integration_flow_as_version",
		Description: "Save an integration flow as a new version (IntegrationDesigntimeArtifactSaveAsVersion).",
	}
}

func deployIntegrationFlowHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input DeployIntegrationFlowInput,
) (
	*mcp.CallToolResult,
	DeployIntegrationFlowOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool deploy_integration_flow for ID: %s, Version: %s", input.ID, input.Version))

	err := client.DeployIntegrationDesigntimeArtifact(ctx, input.ID, input.Version)
	if err != nil {
		return nil, DeployIntegrationFlowOutput{}, err
	}

	output := DeployIntegrationFlowOutput{
		Message: fmt.Sprintf("Deployment of integration flow '%s' (version: %s) initiated successfully.", input.ID, input.Version),
	}

	return nil, output, nil
}

func saveIntegrationFlowAsVersionHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input SaveIntegrationFlowAsVersionInput,
) (
	*mcp.CallToolResult,
	SaveIntegrationFlowAsVersionOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool save_integration_flow_as_version for ID: %s, SaveAsVersion %s", input.ID, input.SaveAsVersion))

	err := client.SaveAsVersionIntegrationDesigntimeArtifact(ctx, input.ID, input.SaveAsVersion)
	if err != nil {
		return nil, SaveIntegrationFlowAsVersionOutput{}, err
	}

	output := SaveIntegrationFlowAsVersionOutput{
		Message: fmt.Sprintf("Integration flow '%s' saved as version '%s' successfully.", input.ID, input.SaveAsVersion),
	}

	return nil, output, nil
}

func undeployRuntimeArtifactHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input UndeployRuntimeArtifactInput,
) (
	*mcp.CallToolResult,
	UndeployRuntimeArtifactOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool undeploy_runtime_artifact for ID: %s", input.ID))

	err := client.UndeployIntegrationRuntimeArtifact(ctx, input.ID)
	if err != nil {
		return nil, UndeployRuntimeArtifactOutput{}, err
	}

	output := UndeployRuntimeArtifactOutput{
		Message: fmt.Sprintf("Undeployment of artifact '%s' initiated successfully.", input.ID),
	}

	return nil, output, nil
}
