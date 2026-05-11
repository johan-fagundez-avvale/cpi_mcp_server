package client

import (
	"context"
	"fmt"
	"strings"

	"cpi-mcp-server/internal/config"
	"cpi-mcp-server/internal/util/logger"
)

func SetMplLogLevel(ctx context.Context, artifactId, logLevel string) (string, error) {
	logger.GetInstance().Debug(fmt.Sprintf("Setting MPL log level for artifact %s to %s", artifactId, logLevel))

	// La API de Operaciones está fuera de /api/v1, así que ajustamos la URL base dinámicamente
	baseURL := config.BaseURL().String()
	baseURL = strings.TrimSuffix(baseURL, "/")
	baseURL = strings.TrimSuffix(baseURL, "/api/v1")
	operationURL := baseURL + "/Operations/com.sap.it.op.tmn.commands.dashboard.webui.IntegrationComponentSetMplLogLevelCommand"

	payload := map[string]string{
		"artifactSymbolicName": artifactId,
		"mplLogLevel":          strings.ToUpper(logLevel),
		"nodeType":             "IFLMAP",
		"runtimeLocationId":    "cloudintegration",
	}

	request := GetInstance(ctx).R().
		SetBody(payload).
		SetURL(operationURL).
		SetHeader("Accept", "*/*"). // Evita el error sobrescribiendo el 'application/json' del cliente global
		SetHeader("Content-Type", "application/json")

	response, err := Post(request)
	if err != nil {
		return "", fmt.Errorf("failed to set MPL log level for artifact '%s': %w", artifactId, err)
	}

	return response.String(), nil
}
