package client

import (
	"context"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

// DeployScriptCollectionDesigntimeArtifact deploys a script collection artifact.
func DeployScriptCollectionDesigntimeArtifact(ctx context.Context, id, version string) error {
	logger.GetInstance().Debug(fmt.Sprintf("Attempting to deploy script collection ID: %s, Version: %s", id, version))
	request := GetInstance(ctx).R().
		SetQueryParam("Id", fmt.Sprintf("'%s'", id)).
		SetQueryParam("Version", fmt.Sprintf("'%s'", version)).
		SetURL("DeployScriptCollectionDesigntimeArtifact")

	response, err := Post(request)
	if err != nil {
		return fmt.Errorf("failed to send deploy request for script collection '%s': %w", id, err)
	}

	if response.StatusCode() != 202 {
		return fmt.Errorf("failed to deploy script collection '%s', unexpected status code: %d, body: %s", id, response.StatusCode(), response.String())
	}

	logger.GetInstance().Debug(fmt.Sprintf("Successfully initiated deployment for script collection ID: %s", id))
	return nil
}
