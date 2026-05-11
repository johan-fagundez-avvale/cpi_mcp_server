package server

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

// GetHttpLogInput defines the input for the tool.
type GetHttpLogInput struct {
	Date string `json:"date" jsonschema:"The date for which to retrieve the HTTP log, in YYYY-MM-DD format."`
}

// GetHttpLogOutput defines the output for the tool.
type GetHttpLogOutput struct {
	LogContent string `json:"logContent"`
}

func getHttpLogTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_http_log",
		Description: "Retrieves the content of the HTTP access log for a specific date. The date must be in YYYY-MM-DD format.",
	}
}

func GetHttpLogHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input GetHttpLogInput,
) (
	*mcp.CallToolResult,
	GetHttpLogOutput,
	error,
) {
	logger.GetInstance().Debug(fmt.Sprintf("executing tool get_http_log for date: %s", input.Date))

	if input.Date == "" {
		return nil, GetHttpLogOutput{}, fmt.Errorf("date parameter is required")
	}

	logFiles, err := client.GetLogFiles(ctx, "LogFileType eq 'HTTP'")
	if err != nil {
		return nil, GetHttpLogOutput{}, err
	}

	logFileNamePrefix := "http_" + input.Date + "_00-00-00.log"
	for _, logFile := range logFiles {
		if strings.HasPrefix(logFile.Name, logFileNamePrefix) {
			logger.GetInstance().Debug(fmt.Sprintf("Found log file '%s' for date %s", logFile.Name, input.Date))
			logContent, err := client.DownloadLogFileContent(ctx, logFile.Name, logFile.Application)
			if err != nil {
				return nil, GetHttpLogOutput{}, err
			}
			logger.GetInstance().Debug(fmt.Sprintf("Successfully retrieved and decompressed log content for %s", logFile.Name))
			return nil, GetHttpLogOutput{LogContent: logContent}, nil
		}
	}

	logger.GetInstance().Warn(fmt.Sprintf("No HTTP log file found for date %s.", input.Date))
	return nil, GetHttpLogOutput{LogContent: fmt.Sprintf("No HTTP log file found for date %s.", input.Date)}, nil
}
