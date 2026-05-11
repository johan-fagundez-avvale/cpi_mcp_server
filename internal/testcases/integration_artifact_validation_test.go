package testcases

import (
	"context"
	"os"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestValidateIntegrationArtifactHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()

	// Usamos el ID y versión extraídos de tu traza HTTP

	input := server.ValidateIntegrationArtifactInput{
		ID:      "Avvale_-_SAP_Integration_Suite_-_SAP_PO_Monitor_-_SPLUNK",
		Version: "1.0.0",
	}

	_, output, err := server.ValidateIntegrationArtifactHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("ValidateIntegrationArtifactHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Resultado de la validación:\n%s", output.Message)
}
