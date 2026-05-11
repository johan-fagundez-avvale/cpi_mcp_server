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

// DownloadScriptCollectionArtifact downloads a script collection artifact as a ZIP,
// extracts specific script files in memory, and returns their content as a map.
func DownloadScriptCollectionArtifact(ctx context.Context, id, version string) (map[string]string, error) {
	logger.GetInstance().Debug(fmt.Sprintf("Downloading script collection ID: %s, Version: %s", id, version))

	// The API for downloading is ScriptCollectionDesigntimeArtifacts
	url := fmt.Sprintf("ScriptCollectionDesigntimeArtifacts(Id='%s',Version='%s')/$value",
		strings.ReplaceAll(id, "'", "''"),
		strings.ReplaceAll(version, "'", "''"))

	request := GetInstance(ctx).R().
		SetURL(url).
		SetHeader("Accept", "application/zip")

	response, err := Get(request)
	if err != nil {
		return nil, fmt.Errorf("failed to download script collection '%s': %w", id, err)
	}

	if response.StatusCode() != 200 {
		return nil, fmt.Errorf("failed to download script collection '%s', unexpected status code: %d, body: %s", id, response.StatusCode(), response.String())
	}

	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body for script collection '%s': %w", id, err)
	}

	zipReader, err := zip.NewReader(bytes.NewReader(bodyBytes), int64(len(bodyBytes)))
	if err != nil {
		return nil, fmt.Errorf("failed to read zip archive for script collection '%s': %w", id, err)
	}

	fileContents := make(map[string]string)

	// Extraemos solo el directorio de scripts y el manifest
	allowedPrefixes := []string{
		"src/main/resources/script/",
		"META-INF/",
	}

	for _, file := range zipReader.File {
		filePath := filepath.ToSlash(file.Name)

		if file.FileInfo().IsDir() {
			continue
		}

		for _, prefix := range allowedPrefixes {
			if strings.HasPrefix(filePath, prefix) {
				rc, err := file.Open()
				if err == nil {
					content, _ := io.ReadAll(rc)
					fileContents[filePath] = string(content)
					rc.Close()
				}
				break
			}
		}
	}

	logger.GetInstance().Debug(fmt.Sprintf("Extracted %d files from script collection %s", len(fileContents), id))
	return fileContents, nil
}
