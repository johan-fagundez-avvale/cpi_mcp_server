package testcases

import (
	"context"
	"os"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestSaveIntegrationArtifactAsVersionHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()

	// Nota: El fichero ZIP local (C:\Users\MikelMaesoZelaya\Downloads\MMZ - Test Logging Scripts.zip)
	// representa este artefacto en CPI, pero la API SaveAsVersion solo requiere el ID y la versión a establecer.
	input := server.SaveIntegrationArtifactAsVersionInput{
		ID:            "MMZ_-_Test_Logging_Scripts",
		SaveAsVersion: "1.0.2.IA",
	}

	_, output, err := server.SaveIntegrationArtifactAsVersionHandler(ctx, nil, input)
	if err != nil {
		t.Fatalf("SaveIntegrationArtifactAsVersionHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Test ejecutado con éxito: %s", output.Message)
}
