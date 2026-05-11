package client

import (
	"context"
	"fmt"
	"strings"
)

// GetIntegrationArtifactConfigurations retrieves the configuration parameters for a specific integration artifact.
func GetIntegrationArtifactConfigurations(ctx context.Context, id, version string) ([]ConfigurationParameter, error) {
	type responseBody struct {
		Data struct {
			Results []ConfigurationParameter `json:"results"`
		} `json:"d"`
	}

	// Escape single quotes for OData URL
	safeID := strings.ReplaceAll(id, "'", "''")
	safeVersion := strings.ReplaceAll(version, "'", "''")

	url := fmt.Sprintf("IntegrationDesigntimeArtifacts(Id='%s',Version='%s')/Configurations", safeID, safeVersion)

	request := GetInstance(ctx).R().
		SetURL(url).
		SetResult(&responseBody{})

	response, err := Get(request)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve configurations for artifact '%s' version '%s': %w", id, version, err)
	}

	return response.Result().(*responseBody).Data.Results, nil
}
