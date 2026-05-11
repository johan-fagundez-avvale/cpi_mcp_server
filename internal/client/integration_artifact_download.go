package client

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"cpi-mcp-server/internal/util/logger"
)

// DownloadIntegrationFlowArtifact downloads an integration flow artifact as a ZIP,
// extracts specific files in memory, and returns their content as a map of file paths to their string content.
func DownloadIntegrationFlowArtifact(ctx context.Context, id, version string) (map[string]string, error) {
	logger.GetInstance().Debug(fmt.Sprintf("Downloading artifact ID: %s, Version: %s", id, version))

	// The API for downloading is IntegrationDesigntimeArtifacts
	url := fmt.Sprintf("IntegrationDesigntimeArtifacts(Id='%s',Version='%s')/$value",
		strings.ReplaceAll(id, "'", "''"),
		strings.ReplaceAll(version, "'", "''"))

	request := GetInstance(ctx).R().
		SetURL(url).
		SetHeader("Accept", "application/zip")

	response, err := Get(request)
	if err != nil {
		return nil, fmt.Errorf("failed to download artifact '%s': %w", id, err)
	}

	if response.StatusCode() != 200 {
		return nil, fmt.Errorf("failed to download artifact '%s', unexpected status code: %d, body: %s", id, response.StatusCode(), response.String())
	}

	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body for artifact '%s': %w", id, err)
	}

	zipReader, err := zip.NewReader(bytes.NewReader(bodyBytes), int64(len(bodyBytes)))
	if err != nil {
		return nil, fmt.Errorf("failed to read zip archive for artifact '%s': %w", id, err)
	}

	fileContents := make(map[string]string)
	allowedPrefixes := []string{
		"src/main/resources/scenarioflows/integrationflow/",
		"src/main/resources/script",
		"src/main/resources/mapping",
		"src/main/resources/",
		"META-INF/",
	}

	for _, file := range zipReader.File {
		filePath := filepath.ToSlash(file.Name)

		if file.FileInfo().IsDir() {
			continue
		}

		isAllowed := false
		for _, prefix := range allowedPrefixes {
			if strings.HasPrefix(filePath, prefix) {
				isAllowed = true
				break
			}
		}

		if isAllowed {
			rc, err := file.Open()
			if err != nil {
				logger.GetInstance().Warn(fmt.Sprintf("could not open file %s in zip: %v", filePath, err))
				continue
			}
			content, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				logger.GetInstance().Warn(fmt.Sprintf("could not read file %s in zip: %v", filePath, err))
				continue
			}
			fileContents[filePath] = string(content)
		}
	}

	logger.GetInstance().Debug(fmt.Sprintf("Extracted %d files from artifact %s", len(fileContents), id))
	return fileContents, nil
}
