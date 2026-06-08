package testcases

import (
	"context"
	"os"
	"testing"

	"cpi-mcp-server/internal/server"
)

func TestGetKeystoreEntriesHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()
	input := server.KeystoreEntriesGetInput{}

	_, output, err := server.GetKeystoreEntriesHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("GetKeystoreEntriesHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Se recuperaron exitosamente %d Keystore Entries", len(output.Results))
	for _, entry := range output.Results {
		t.Logf("Keystore Entry: Alias=%s, KeyType=%s, KeySize=%s, ValidNotAfter=%s", entry.Alias, entry.KeyType, entry.KeySize, entry.ValidNotAfter)
	}
}
