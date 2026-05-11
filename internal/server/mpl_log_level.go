package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type SetMplLogLevelInput struct {
	ArtifactID string `json:"artifactId" jsonschema:"The ID (symbolic name) of the integration artifact (e.g. iFlow)."`
	LogLevel   string `json:"logLevel" jsonschema:"The desired log level. Allowed values: NONE, ERROR, INFO, DEBUG, TRACE."`
}

type SetMplLogLevelOutput struct {
	Response string `json:"response"`
}

func setMplLogLevelTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "set_mpl_log_level",
		Description: "Set the Message Processing Log (MPL) log level for a deployed integration artifact. Allowed log levels are: NONE, ERROR, INFO, DEBUG, TRACE.",
	}
}

func SetMplLogLevelHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input SetMplLogLevelInput,
) (
	*mcp.CallToolResult,
	SetMplLogLevelOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool set_mpl_log_level for artifact ID: %s, level: %s", input.ArtifactID, input.LogLevel))

	response, err := client.SetMplLogLevel(ctx, input.ArtifactID, input.LogLevel)
	if err != nil {
		return nil, SetMplLogLevelOutput{}, err
	}

	return nil, SetMplLogLevelOutput{Response: response}, nil
}
