package testcases

import (
	"context"
	"os"
	"strings"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestDownloadValueMappingArtifactHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()
	input := server.DownloadValueMappingInput{
		ID:      "Common_-_Error_Notification_VM",
		Version: "1.1.3",
	}

	_, output, err := server.DownloadValueMappingArtifactHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("DownloadValueMappingArtifactHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Se descargó el contenido del Value Mapping")
	if output.Content == "" {
		t.Errorf("Se esperaba que el Value Mapping contuviera contenido XML, pero está vacío")
	} else {
		// Verificamos de forma muy básica que el XML de verdad contiene las propiedades esperadas
		if !strings.Contains(output.Content, "IFLOW") {
			t.Errorf("El contenido no contiene el texto esperado 'IFLOW'")
		}
		if !strings.Contains(output.Content, "EMAIL") {
			t.Errorf("El contenido no contiene el texto esperado 'EMAIL'")
		}
	}
}
