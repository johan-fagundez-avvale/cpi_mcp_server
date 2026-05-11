package testcases

import (
	"context"
	"os"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestGetDataStoresHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()
	input := server.DataStoresGetInput{}

	_, output, err := server.GetDataStoresHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("GetDataStoresHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Se recuperaron exitosamente %d Data Stores", len(output.Results))
	if len(output.Results) > 0 {
		t.Logf("Ejemplo del primer Data Store: %s (iFlow asociado: %s, Mensajes: %s)", output.Results[0].Name, output.Results[0].IntegrationFlow, output.Results[0].NumberOfMessages)
	}
}
