package testcases

import (
	"context"
	"os"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestSetMplLogLevelHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()

	input := server.SetMplLogLevelInput{
		ArtifactID: "Avvale_-_SAP_Integration_Suite_-_SAP_PO_Monitor_-_SPLUNK",
		LogLevel:   "TRACE",
	}

	_, output, err := server.SetMplLogLevelHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("SetMplLogLevelHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Nivel de log cambiado exitosamente para el artefacto %s a %s", input.ArtifactID, input.LogLevel)
	t.Logf("Respuesta del servidor (XML):\n%s", output.Response)
}
