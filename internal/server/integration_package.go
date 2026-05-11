package server

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type IntegrationPackagesGetInput struct{}

type IntegrationPackagesSearchInput struct {
	ID      string `json:"id,omitempty" jsonschema:"Integration package ID"`
	Version string `json:"version,omitempty" jsonschema:"Version"`
	Name    string `json:"name,omitempty" jsonschema:"Name"`
	Vendor  string `json:"vendor,omitempty" jsonschema:"Vendor"`
	Mode    string `json:"mode,omitempty" jsonschema:"Mode"`
}

type IntegrationPackagesOutput struct {
	Results []IntegrationPackage `json:"results"`
}

func getIntegrationPackagesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_integration_packages",
		Description: "Get all integration packages",
	}
}

func searchIntegrationPackagesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_integration_packages",
		Description: "Search integration packages by ID, version, name, vendor or mode (READ_ONLY,CONFIGURE_ONLY, EDIT_ALLOWED ...). Filter is optional",
	}
}

func getIntegrationPackagesHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ IntegrationPackagesGetInput,
) (
	*mcp.CallToolResult,
	IntegrationPackagesOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool get_integration_packages")

	integrationPackages, err := client.IntegrationPackages(ctx, "")
	if err != nil {
		return nil, IntegrationPackagesOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("integration packages found: %d", len(integrationPackages)))

	results := convert(integrationPackages, convertIntegrationPackage)

	return nil, IntegrationPackagesOutput{Results: results}, nil
}

func searchIntegrationPackagesHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input IntegrationPackagesSearchInput,
) (
	*mcp.CallToolResult,
	IntegrationPackagesOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool search_integration_packages")

	// Fetch all packages without server-side $filter.
	// Some CPI tenants (e.g. trial) return 501 when $filter is applied to
	// IntegrationPackages, so we filter client-side instead.
	integrationPackages, err := client.IntegrationPackages(ctx, "")
	if err != nil {
		return nil, IntegrationPackagesOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("integration packages retrieved for in-memory filtering: %d", len(integrationPackages)))

	// Apply filters in-memory
	var filtered []client.IntegrationPackage
	for _, pkg := range integrationPackages {
		if input.ID != "" && !strings.EqualFold(pkg.ID, input.ID) {
			continue
		}
		if input.Version != "" && !strings.EqualFold(pkg.Version, input.Version) {
			continue
		}
		if input.Name != "" && !strings.Contains(strings.ToLower(pkg.Name), strings.ToLower(input.Name)) {
			continue
		}
		if input.Vendor != "" && !strings.EqualFold(pkg.Vendor, input.Vendor) {
			continue
		}
		if input.Mode != "" && !strings.EqualFold(pkg.Mode, input.Mode) {
			continue
		}
		filtered = append(filtered, pkg)
	}

	logger.GetInstance().Debug(fmt.Sprintf("integration packages after in-memory filter: %d", len(filtered)))

	results := convert(filtered, convertIntegrationPackage)

	return nil, IntegrationPackagesOutput{Results: results}, nil
}
