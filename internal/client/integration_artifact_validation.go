package client

import (
	"context"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

// ValidateIntegrationDesigntimeArtifact validates an integration flow artifact.
func ValidateIntegrationDesigntimeArtifact(ctx context.Context, id, version string) (string, error) {
	logger.GetInstance().Debug(fmt.Sprintf("Attempting to validate artifact ID: %s, Version: %s", id, version))
	request := GetInstance(ctx).R().
		SetQueryParam("Id", fmt.Sprintf("'%s'", id)).
		SetQueryParam("Version", fmt.Sprintf("'%s'", version)).
		SetURL("ValidateIntegrationDesigntimeArtifact")

	response, err := Post(request)
	if err != nil {
		return "", fmt.Errorf("failed to send validate request for artifact '%s': %w", id, err)
	}

	if response.StatusCode() != 200 && response.StatusCode() != 202 {
		return "", fmt.Errorf("failed to validate artifact '%s', unexpected status code: %d, body: %s", id, response.StatusCode(), response.String())
	}

	logger.GetInstance().Debug(fmt.Sprintf("Successfully initiated validation for artifact ID: %s", id))
	return response.String(), nil
}
