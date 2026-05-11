package testcases

import (
	"context"
	"os"
	"testing"
	"time"

	"cpi-mcp-server/internal/server"
)

func TestSearchMessageProcessingLogsHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()

	// Calculamos la fecha y hora de ayer exactamente hace 24 horas.
	// SAP CPI espera el formato 'YYYY-MM-DDTHH:MM:SS'
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02T15:04:05")

	input := server.MessageProcessingLogsSearchInput{
		LogStart: yesterday,
	}

	_, output, err := server.SearchMessageProcessingLogsHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("SearchMessageProcessingLogsHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Se encontraron %d logs de procesamiento de mensajes desde %s", len(output.Results), yesterday)
	if len(output.Results) > 0 {
		t.Logf("Ejemplo del primer log encontrado: ID Correlación: %s, Estado: %s, Fecha de Inicio: %s",
			output.Results[0].CorrelationId,
			output.Results[0].Status,
			output.Results[0].LogStart)
	}
}

func TestGetMessageProcessingLogAttachmentsHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()

	input := server.MessageProcessingLogAttachmentsGetInput{
		MessageGuid: "AGn6LSp9tqYJUFMuCbIgCaHi3JpV",
	}

	_, output, err := server.GetMessageProcessingLogAttachmentsHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("GetMessageProcessingLogAttachmentsHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Se descargaron %d adjuntos para el mensaje %s", len(output.Attachments), input.MessageGuid)
	if len(output.Attachments) == 0 {
		t.Logf("El mensaje no tiene adjuntos o ya han expirado en SAP CPI.")
	} else {
		for name, content := range output.Attachments {
			// Mostramos los primeros 100 caracteres del payload como muestra
			snippet := content
			if len(content) > 100 {
				snippet = content[:100] + "..."
			}
			t.Logf("Adjunto: %s | Tamaño: %d bytes | Contenido: %s", name, len(content), snippet)
		}
	}
}

func TestGetMessageProcessingLogErrorHandler_Integration(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()
	input := server.MessageProcessingLogErrorGetInput{
		MessageGuid: "AGnGVgro42gSOQNamY6_ZtTHU4Le",
	}

	_, output, err := server.GetMessageProcessingLogErrorHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("GetMessageProcessingLogErrorHandler devolvió un error inesperado: %v", err)
	}

	t.Logf("Se recuperó la traza de error para el mensaje %s", input.MessageGuid)
	if output.ErrorInformation != "" {
		t.Logf("Detalle del error:\n%s", output.ErrorInformation)
	}
}
