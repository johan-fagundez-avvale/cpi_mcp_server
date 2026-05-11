package client

import (
	"context"
	"fmt"
	"strings"

	"cpi-mcp-server/internal/util/logger"
)

// SaveValueMappingDesigntimeArtifactAsVersion specifically saves a value mapping artifact as a new version.
func SaveValueMappingDesigntimeArtifactAsVersion(ctx context.Context, id, saveAsVersion string) error {
	logger.GetInstance().Debug(fmt.Sprintf("Attempting to save value mapping ID: %s as version: %s", id, saveAsVersion))
	request := GetInstance(ctx).R().
		SetQueryParam("Id", fmt.Sprintf("'%s'", strings.ReplaceAll(id, "'", "''"))).
		SetQueryParam("SaveAsVersion", fmt.Sprintf("'%s'", strings.ReplaceAll(saveAsVersion, "'", "''"))).
		SetURL("ValueMappingDesigntimeArtifactSaveAsVersion")

	_, err := Post(request)
	if err != nil {
		return fmt.Errorf("failed to save version for value mapping '%s': %w", id, err)
	}

	logger.GetInstance().Debug(fmt.Sprintf("Successfully saved value mapping ID: %s as version: %s", id, saveAsVersion))
	return nil
}
