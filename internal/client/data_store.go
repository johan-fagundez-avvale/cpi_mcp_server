package client

import (
	"context"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

// GetDataStores retrieves all data stores.
func GetDataStores(ctx context.Context) ([]DataStore, error) {
	type responseBody struct {
		Data struct {
			Results []DataStore `json:"results"`
		} `json:"d"`
	}

	request := GetInstance(ctx).R().
		SetURL("DataStores").
		SetResult(&responseBody{})

	response, err := Get(request)
	if err != nil {
		logger.GetInstance().Error(fmt.Sprintf("Failed to retrieve data stores: %v", err))
		return nil, fmt.Errorf("failed to retrieve data stores: %w", err)
	}

	return response.Result().(*responseBody).Data.Results, nil
}
