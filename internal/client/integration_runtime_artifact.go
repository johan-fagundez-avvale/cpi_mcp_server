package client

import (
	"context"
	"fmt"
)

func IntegrationRuntimeArtifacts(ctx context.Context, filter string) ([]IntegrationRuntimeArtifact, error) {
	type responseBody struct {
		Data struct {
			Results []IntegrationRuntimeArtifact `json:"results"`
		} `json:"d"`
	}

	request := GetInstance(ctx).R().
		SetURL("IntegrationRuntimeArtifacts").
		SetResult(&responseBody{})

	if filter != "" {
		request.SetQueryParam("$filter", filter)
	}

	response, err := Get(request)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve integration runtime artifacts: %w", err)
	}

	return response.Result().(*responseBody).Data.Results, nil
}
