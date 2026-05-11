package client

import (
	"context"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

// DeployValueMappingDesigntimeArtifact deploys a value mapping artifact.
func DeployValueMappingDesigntimeArtifact(ctx context.Context, id, version string) error {
	logger.GetInstance().Debug(fmt.Sprintf("Attempting to deploy value mapping ID: %s, Version: %s", id, version))
	request := GetInstance(ctx).R().
		SetQueryParam("Id", fmt.Sprintf("'%s'", id)).
		SetQueryParam("Version", fmt.Sprintf("'%s'", version)).
		SetURL("DeployValueMappingDesigntimeArtifact")

	response, err := Post(request)
	if err != nil {
		return fmt.Errorf("failed to send deploy request for value mapping '%s': %w", id, err)
	}

	if response.StatusCode() != 202 {
		return fmt.Errorf("failed to deploy value mapping '%s', unexpected status code: %d, body: %s", id, response.StatusCode(), response.String())
	}

	logger.GetInstance().Debug(fmt.Sprintf("Successfully initiated deployment for value mapping ID: %s", id))
	return nil
}
