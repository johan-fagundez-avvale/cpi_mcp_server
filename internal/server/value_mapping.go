package server

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type ValueMappingsGetInput struct{}

type ValueMappingsSearchInput struct {
	ID      string `json:"id" jsonschema:"Value mapping ID"`
	Version string `json:"version" jsonschema:"Version"`
	Name    string `json:"name" jsonschema:"Name"`
}

type ValueMappingsOutput struct {
	Results []ValueMapping `json:"results"`
}

type DeployValueMappingArtifactInput struct {
	ID      string `json:"id" jsonschema:"ID of the value mapping artifact to deploy."`
	Version string `json:"version" jsonschema:"Version of the value mapping artifact to deploy. Defaults to 'active'. Can be 'active' or a specific version like '1.0.5'."`
}

type DeployValueMappingArtifactOutput struct {
	Message string `json:"message"`
}

func getValueMappingsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_value_mappings",
		Description: "Get all value mappings",
	}
}

func searchValueMappingsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_value_mappings",
		Description: "Search value mappings by ID, version or name",
	}
}

func deployValueMappingArtifactTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "deploy_value_mapping_artifact",
		Description: "Deploy a value mapping artifact by its ID and version.",
	}
}

func getValueMappingsHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ ValueMappingsGetInput,
) (
	*mcp.CallToolResult,
	ValueMappingsOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool get_value_mappings")

	valueMappings, err := client.ValueMappings(ctx)
	if err != nil {
		return nil, ValueMappingsOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("value mappings found: %d", len(valueMappings)))

	results := convert(valueMappings, convertValueMapping)

	return nil, ValueMappingsOutput{Results: results}, nil
}

func deployValueMappingArtifactHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input DeployValueMappingArtifactInput,
) (
	*mcp.CallToolResult,
	DeployValueMappingArtifactOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool deploy_value_mapping_artifact for ID: %s, Version: %s", input.ID, input.Version))

	version := input.Version
	if version == "" {
		version = "active"
	}

	err := client.DeployValueMappingDesigntimeArtifact(ctx, input.ID, version)
	if err != nil {
		return nil, DeployValueMappingArtifactOutput{}, err
	}

	output := DeployValueMappingArtifactOutput{
		Message: fmt.Sprintf("Deployment of value mapping '%s' (version: %s) initiated successfully.", input.ID, version),
	}

	return nil, output, nil
}

func searchValueMappingsHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input ValueMappingsSearchInput,
) (
	*mcp.CallToolResult,
	ValueMappingsOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool search_value_mappings")

	valueMappings, err := client.ValueMappings(ctx)
	if err != nil {
		return nil, ValueMappingsOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("value mappings found: %d", len(valueMappings)))

	matches := slices.Collect(func(yield func(client.ValueMapping) bool) {
		for _, valueMapping := range valueMappings {
			if input.ID != "" && (valueMapping.ID == "" ||
				!strings.Contains(strings.ToLower(valueMapping.ID), strings.ToLower(input.ID))) {
				continue
			}

			if input.Version != "" && (valueMapping.Version == "" ||
				!strings.Contains(strings.ToLower(valueMapping.Version), strings.ToLower(input.Version))) {
				continue
			}

			if input.Name != "" && (valueMapping.Name == "" ||
				!strings.Contains(strings.ToLower(valueMapping.Name), strings.ToLower(input.Name))) {
				continue
			}

			if !yield(valueMapping) {
				return
			}
		}
	})

	logger.GetInstance().Debug(fmt.Sprintf("matches found: %d", len(matches)))

	results := convert(matches, convertValueMapping)

	return nil, ValueMappingsOutput{Results: results}, nil
}

type DownloadValueMappingInput struct {
	ID      string `json:"id" jsonschema:"Value mapping ID"`
	Version string `json:"version" jsonschema:"Version of the value mapping. Defaults to 'active'."`
}

type DownloadValueMappingOutput struct {
	Content string `json:"content"`
}

func downloadValueMappingArtifactTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_value_mapping_content",
		Description: "Downloads a value mapping artifact by ID and version and returns the content of its XML files (e.g., value_mapping.xml).",
	}
}

func DownloadValueMappingArtifactHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input DownloadValueMappingInput,
) (
	*mcp.CallToolResult,
	DownloadValueMappingOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool get_value_mapping_content for ID: %s, Version: %s", input.ID, input.Version))

	version := input.Version
	if version == "" {
		version = "active"
	}

	files, err := client.DownloadValueMappingArtifact(ctx, input.ID, version)
	if err != nil {
		return nil, DownloadValueMappingOutput{}, err
	}

	// Extract the main XML content (preferring value_mapping.xml)
	var content string
	if val, ok := files["value_mapping.xml"]; ok {
		content = val
	} else if len(files) > 0 {
		// Fallback to the first found XML if value_mapping.xml is missing
		for _, v := range files {
			content = v
			break
		}
	}

	return nil, DownloadValueMappingOutput{Content: content}, nil
}

type UpsertValueMappingInput struct {
	ID           string `json:"id" jsonschema:"Value mapping ID"`
	Version      string `json:"version" jsonschema:"Version of the value mapping. Defaults to 'active'."`
	SrcAgency    string `json:"srcAgency" jsonschema:"Source Agency"`
	SrcId        string `json:"srcId" jsonschema:"Source ID"`
	TgtAgency    string `json:"tgtAgency" jsonschema:"Target Agency"`
	TgtId        string `json:"tgtId" jsonschema:"Target ID"`
	SrcValue     string `json:"srcValue" jsonschema:"Source Value"`
	TgtValue     string `json:"tgtValue" jsonschema:"Target Value"`
	IsConfigured string `json:"isConfigured" jsonschema:"Is Configured (true/false)"`
}

type UpsertValueMappingOutput struct {
	Message string `json:"message"`
}

func upsertValueMappingTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "upsert_value_mapping",
		Description: "Create or update a value mapping entry by providing agencies, IDs, and values.",
	}
}

func UpsertValueMappingHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input UpsertValueMappingInput,
) (
	*mcp.CallToolResult,
	UpsertValueMappingOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool upsert_value_mapping for ID: %s", input.ID))

	version := input.Version
	if version == "" {
		version = "active"
	}

	err := client.UpsertValueMapping(ctx, client.UpsertValueMappingInput{
		ID:           input.ID,
		Version:      version,
		SrcAgency:    input.SrcAgency,
		SrcId:        input.SrcId,
		TgtAgency:    input.TgtAgency,
		TgtId:        input.TgtId,
		SrcValue:     input.SrcValue,
		TgtValue:     input.TgtValue,
		IsConfigured: input.IsConfigured,
	})
	if err != nil {
		return nil, UpsertValueMappingOutput{}, err
	}

	return nil, UpsertValueMappingOutput{Message: "Value mapping entry successfully upserted."}, nil
}

type SaveValueMappingAsVersionInput struct {
	ID            string `json:"id" jsonschema:"Value mapping ID"`
	SaveAsVersion string `json:"saveAsVersion" jsonschema:"New version of the value mapping (e.g. '1.0.5')"`
}

type SaveValueMappingAsVersionOutput struct {
	Message string `json:"message"`
}

func saveValueMappingAsVersionTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "save_value_mapping_as_version",
		Description: "Save a new version of a value mapping artifact.",
	}
}

func SaveValueMappingAsVersionHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input SaveValueMappingAsVersionInput,
) (
	*mcp.CallToolResult,
	SaveValueMappingAsVersionOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool save_value_mapping_as_version for ID: %s, new version: %s", input.ID, input.SaveAsVersion))

	err := client.SaveValueMappingDesigntimeArtifactAsVersion(ctx, input.ID, input.SaveAsVersion)
	if err != nil {
		return nil, SaveValueMappingAsVersionOutput{}, err
	}

	return nil, SaveValueMappingAsVersionOutput{Message: fmt.Sprintf("Value mapping '%s' was successfully saved as version '%s'.", input.ID, input.SaveAsVersion)}, nil
}
