package client

import (
	"context"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

func IntegrationPackages(ctx context.Context, filter string) ([]IntegrationPackage, error) {
	type responseBody struct {
		Data struct {
			Results []IntegrationPackage `json:"results"`
		} `json:"d"`
	}

	request := GetInstance(ctx).R().
		SetURL("IntegrationPackages").
		SetResult(&responseBody{})

	if filter != "" {
		request.SetQueryParam("$filter", filter)
	}

	logger.GetInstance().Debug(fmt.Sprintf("Retrieving integration packages with URL: %s, filter: %s", request.URL, filter))
	response, err := Get(request)
	if err != nil {
		logger.GetInstance().Error(fmt.Sprintf("Failed to retrieve integration packages: %v", err))
		return nil, fmt.Errorf("failed to retrieve integration packages: %w", err)
	}

	return response.Result().(*responseBody).Data.Results, nil
}
