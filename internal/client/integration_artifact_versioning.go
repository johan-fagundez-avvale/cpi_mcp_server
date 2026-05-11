package client

import (
	"context"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

// SaveIntegrationDesigntimeArtifactAsVersion saves an integration artifact as a specific new version.
func SaveIntegrationDesigntimeArtifactAsVersion(ctx context.Context, id, saveAsVersion string) error {
	logger.GetInstance().Debug(fmt.Sprintf("Attempting to save artifact ID: %s as version: %s", id, saveAsVersion))
	request := GetInstance(ctx).R().
		SetQueryParam("Id", fmt.Sprintf("'%s'", id)).
		SetQueryParam("SaveAsVersion", fmt.Sprintf("'%s'", saveAsVersion)).
		SetURL("IntegrationDesigntimeArtifactSaveAsVersion")

	_, err := Post(request)
	if err != nil {
		return fmt.Errorf("failed to send save as version request for artifact '%s': %w", id, err)
	}

	logger.GetInstance().Debug(fmt.Sprintf("Successfully saved artifact ID: %s as version: %s", id, saveAsVersion))
	return nil
}
