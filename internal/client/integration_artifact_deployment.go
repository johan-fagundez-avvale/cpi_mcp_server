package client

import (
	"context"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

// DeployIntegrationDesigntimeArtifact deploys an integration artifact.
func DeployIntegrationDesigntimeArtifact(ctx context.Context, id, version string) error {
	logger.GetInstance().Debug(fmt.Sprintf("Attempting to deploy artifact ID: %s, Version: %s", id, version))
	request := GetInstance(ctx).R().
		SetQueryParam("Id", fmt.Sprintf("'%s'", id)).
		SetQueryParam("Version", fmt.Sprintf("'%s'", version)).
		SetURL("DeployIntegrationDesigntimeArtifact")

	response, err := Post(request)
	if err != nil {
		return fmt.Errorf("failed to send deploy request for artifact '%s': %w", id, err)
	}

	if response.StatusCode() != 202 {
		return fmt.Errorf("failed to deploy artifact '%s', unexpected status code: %d, body: %s", id, response.StatusCode(), response.String())
	}

	logger.GetInstance().Debug(fmt.Sprintf("Successfully initiated deployment for artifact ID: %s", id))
	return nil
}

// UndeployIntegrationRuntimeArtifact undeploys an integration artifact.
func SaveAsVersionIntegrationDesigntimeArtifact(ctx context.Context, id, saveAsVersion string) error {
	logger.GetInstance().Debug(fmt.Sprintf("Attempting to save artifact ID: %s as version: %s", id, saveAsVersion))
	request := GetInstance(ctx).R().
		SetQueryParam("Id", fmt.Sprintf("'%s'", id)).
		SetQueryParam("SaveAsVersion", fmt.Sprintf("'%s'", saveAsVersion)).
		SetURL("IntegrationDesigntimeArtifactSaveAsVersion")

	response, err := Post(request)
	if err != nil {
		return fmt.Errorf("failed to send save-as-version request for artifact '%s': %w", id, err)
	}

	if response.StatusCode() != 200 && response.StatusCode() != 204 {
		return fmt.Errorf("failed to save artifact '%s' as version '%s', unexpected status code: %d, body: %s", id, saveAsVersion, response.StatusCode(), response.String())
	}

	logger.GetInstance().Debug(fmt.Sprintf("Successfully saved artifact ID: %s as version: %s", id, saveAsVersion))
	return nil
}

func UndeployIntegrationRuntimeArtifact(ctx context.Context, id string) error {
	logger.GetInstance().Debug(fmt.Sprintf("Attempting to undeploy artifact ID: %s", id))
	request := GetInstance(ctx).R().
		SetPathParam("Id", id).
		SetURL("IntegrationRuntimeArtifacts('{Id}')")

	response, err := Delete(request)
	if err != nil {
		return fmt.Errorf("failed to send undeploy request for artifact '%s': %w", id, err)
	}

	if response.StatusCode() != 202 {
		return fmt.Errorf("failed to undeploy artifact '%s', unexpected status code: %d, body: %s", id, response.StatusCode(), response.String())
	}

	logger.GetInstance().Debug(fmt.Sprintf("Successfully initiated undeployment for artifact ID: %s", id))
	return nil
}
