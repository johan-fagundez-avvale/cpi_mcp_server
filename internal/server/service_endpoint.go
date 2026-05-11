package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type ServiceEndpointsGetInput struct{}

type ServiceEndpointsOutput struct {
	Results []ServiceEndpoint `json:"results"`
}

func getServiceEndpointsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_service_endpoints",
		Description: "Get all service endpoints, including their entry points and API definitions.",
	}
}

func GetServiceEndpointsHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ ServiceEndpointsGetInput,
) (
	*mcp.CallToolResult,
	ServiceEndpointsOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool get_service_endpoints")

	serviceEndpoints, err := client.ServiceEndpoints(ctx)
	if err != nil {
		return nil, ServiceEndpointsOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("service endpoints found: %d", len(serviceEndpoints)))

	results := convert(serviceEndpoints, convertServiceEndpoint)

	return nil, ServiceEndpointsOutput{Results: results}, nil
}
