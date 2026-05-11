package testcases

import (
	"context"
	"os"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestGetHttpLogHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()

	testDate := "2026-05-05"

	input := server.GetHttpLogInput{
		Date: testDate,
	}

	_, output, err := server.GetHttpLogHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("GetHttpLogHandler devolvió un error inesperado: %v", err)
	}

	if output.LogContent == "" || output.LogContent == "No HTTP log file found for date "+testDate+"." {
		t.Logf("No se encontraron logs HTTP para la fecha %s.", testDate)
	} else {
		t.Logf("Se descargaron los logs HTTP exitosamente. Longitud del contenido: %d caracteres", len(output.LogContent))

		// Imprimimos solo los primeros 250 caracteres para no saturar la consola
		if len(output.LogContent) > 250 {
			t.Logf("Muestra del log (primeros 250 caracteres):\n%s...", output.LogContent[:250])
		} else {
			t.Logf("Contenido del log:\n%s", output.LogContent)
		}
	}
}
