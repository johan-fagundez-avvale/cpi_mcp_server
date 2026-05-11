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

// DownloadValueMappingArtifact downloads a value mapping artifact as a ZIP,
// extracts all .xml files in memory (including value_mapping.xml), and returns their content as a map.
func DownloadValueMappingArtifact(ctx context.Context, id, version string) (map[string]string, error) {
	logger.GetInstance().Debug(fmt.Sprintf("Downloading value mapping ID: %s, Version: %s", id, version))

	url := fmt.Sprintf("ValueMappingDesigntimeArtifacts(Id='%s',Version='%s')/$value",
		strings.ReplaceAll(id, "'", "''"),
		strings.ReplaceAll(version, "'", "''"))

	request := GetInstance(ctx).R().
		SetURL(url).
		SetHeader("Accept", "application/zip")

	response, err := Get(request)
	if err != nil {
		return nil, fmt.Errorf("failed to download value mapping '%s': %w", id, err)
	}

	if response.StatusCode() != 200 {
		return nil, fmt.Errorf("failed to download value mapping '%s', unexpected status code: %d, body: %s", id, response.StatusCode(), response.String())
	}

	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body for value mapping '%s': %w", id, err)
	}

	zipReader, err := zip.NewReader(bytes.NewReader(bodyBytes), int64(len(bodyBytes)))
	if err != nil {
		return nil, fmt.Errorf("failed to read zip archive for value mapping '%s': %w", id, err)
	}

	fileContents := make(map[string]string)

	for _, file := range zipReader.File {
		filePath := filepath.ToSlash(file.Name)

		if file.FileInfo().IsDir() {
			continue
		}

		// Typically we want value_mapping.xml, but extracting all .xml is safer
		if strings.HasSuffix(filePath, ".xml") {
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

	logger.GetInstance().Debug(fmt.Sprintf("Extracted %d files from value mapping %s", len(fileContents), id))
	return fileContents, nil
}
