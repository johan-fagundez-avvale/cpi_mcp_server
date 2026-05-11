package client

import (
	"context"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

func ServiceEndpoints(ctx context.Context) ([]ServiceEndpoint, error) {
	type responseBody struct {
		Data struct {
			Results []ServiceEndpoint `json:"results"`
		} `json:"d"`
	}

	request := GetInstance(ctx).R().
		SetURL("ServiceEndpoints?$expand=EntryPoints,ApiDefinitions").
		SetResult(&responseBody{})

	response, err := Get(request)
	if err != nil {
		logger.GetInstance().Error(fmt.Sprintf("Failed to retrieve service endpoints: %v", err))
		return nil, fmt.Errorf("failed to retrieve service endpoints: %w", err)
	}

	return response.Result().(*responseBody).Data.Results, nil
}
