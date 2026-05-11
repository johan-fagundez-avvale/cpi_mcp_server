package testcases

import (
	"context"
	"os"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestGetIntegrationFlowDetailsHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	// Reutilizamos setupIntegrationTest que ya definimos en jms_queue_test.go
	setupIntegrationTest(t)

	ctx := context.Background()
	input := server.GetIntegrationFlowDetailsInput{
		ID:      "Avvale_-_SAP_Integration_Suite_-_SAP_PO_Monitor_-_SPLUNK",
		Version: "1.0.0",
	}

	_, output, err := server.GetIntegrationFlowDetailsHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("GetIntegrationFlowDetailsHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Se descargaron %d archivos/entradas del Integration Flow", len(output.Files))
	if len(output.Files) == 0 {
		t.Errorf("Se esperaba que el Integration Flow contuviera archivos, pero el mapa devuelto está vacío")
	} else {
		for fileName := range output.Files {
			t.Logf("Archivo extraído: %s", fileName)
		}
	}
}
