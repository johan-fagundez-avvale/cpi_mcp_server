package testcases

import (
	"context"
	"os"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestGetScriptCollectionDetailsHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()
	input := server.GetScriptCollectionDetailsInput{
		ID:      "Groovy_Logging_Scripts",
		Version: "active",
	}

	_, output, err := server.GetScriptCollectionDetailsHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("GetScriptCollectionDetailsHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Se descargaron %d archivos de la Script Collection", len(output.Files))
	if len(output.Files) == 0 {
		t.Errorf("Se esperaba que la Script Collection contuviera archivos, pero el mapa devuelto está vacío")
	} else {
		for fileName, content := range output.Files {
			snippet := content
			if len(content) > 100 {
				snippet = content[:100] + "..."
			}
			t.Logf("Archivo extraído: %s | Muestra: %s", fileName, snippet)
		}
	}
}
