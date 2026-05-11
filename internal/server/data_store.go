package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type DataStoresGetInput struct{}

type DataStoresOutput struct {
	Results []DataStore `json:"results"`
}

func getDataStoresTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_data_stores",
		Description: "Get all data stores, including their number of messages and associated integration flow.",
	}
}

func GetDataStoresHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ DataStoresGetInput,
) (
	*mcp.CallToolResult,
	DataStoresOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool get_data_stores")

	dataStores, err := client.GetDataStores(ctx)
	if err != nil {
		return nil, DataStoresOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("data stores found: %d", len(dataStores)))

	results := convert(dataStores, convertDataStore)

	return nil, DataStoresOutput{Results: results}, nil
}
