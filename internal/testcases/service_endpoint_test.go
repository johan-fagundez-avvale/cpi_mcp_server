package testcases

import (
	"context"
	"os"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestGetServiceEndpointsHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()
	input := server.ServiceEndpointsGetInput{}

	_, output, err := server.GetServiceEndpointsHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("GetServiceEndpointsHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Se recuperaron exitosamente %d Service Endpoints", len(output.Results))
	if len(output.Results) > 0 {
		t.Logf("Ejemplo del primer Endpoint: %s (Protocolo: %s)", output.Results[0].Name, output.Results[0].Protocol)
	}
}
