package testcases

import (
	"context"
	"os"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestGetIntegrationArtifactConfigurationHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()
	input := server.GetIntegrationArtifactConfigurationInput{
		ID:      "Avvale_-_SAP_Integration_Suite_-_SAP_PO_Monitor_-_SPLUNK",
		Version: "1.0.0",
	}

	_, output, err := server.GetIntegrationArtifactConfigurationHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("GetIntegrationArtifactConfigurationHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Se recuperaron %d parámetros de configuración del artefacto", len(output.Results))
	for _, config := range output.Results {
		t.Logf("Clave: %s | Valor: %s | Tipo: %s", config.Key, config.Value, config.DataType)
	}
}
