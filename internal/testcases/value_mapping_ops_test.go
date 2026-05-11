package testcases

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"cpi-mcp-server/internal/server"
)

func TestUpsertValueMappingHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()
	timestamp := time.Now().Format("20060102150405")
	input := server.UpsertValueMappingInput{
		ID:           "MMZ_-_JMS_ECONOMY_-_RETRIES",
		Version:      "active",
		SrcAgency:    "INBOUND_MESSAGE",
		SrcId:        "QUEUE_ECONOMY_KEYS",
		TgtAgency:    "OUTBOUND_MESSAGE",
		TgtId:        "MAX_RETRIES",
		SrcValue:     fmt.Sprintf("TestValue_%s", timestamp),
		TgtValue:     "15",
		IsConfigured: "true",
	}

	_, output, err := server.UpsertValueMappingHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("UpsertValueMappingHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Upsert exitoso: %s", output.Message)
}

func TestSaveValueMappingAsVersionHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()
	input := server.SaveValueMappingAsVersionInput{
		ID:            "MMZ_-_JMS_ECONOMY_-_RETRIES",
		SaveAsVersion: "1.0.0.TestCaseMCP",
	}

	_, output, err := server.SaveValueMappingAsVersionHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("SaveValueMappingAsVersionHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("SaveAsVersion exitoso: %s", output.Message)
}
