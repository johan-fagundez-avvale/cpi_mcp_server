package testcases

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"
	"cpi-mcp-server/internal/config"
	"cpi-mcp-server/internal/server"
	"cpi-mcp-server/internal/util/logger"
	// "cpi-mcp-server/internal/client" // Descomentar si client requiere Init()
)

// setupIntegrationTest carga el archivo .env y configura la aplicación
// para realizar peticiones reales contra el tenant de CPI.
func setupIntegrationTest(t *testing.T) {
	envPath := filepath.Join("..", "..", ".env")

	err := godotenv.Load(envPath)
	if err != nil {
		t.Fatalf("Error cargando el archivo .env en %s: %v", envPath, err)
	}

	// Inicializamos la configuración real utilizando viper y el .env cargado
	err = config.Init()
	if err != nil {
		t.Fatalf("Error inicializando config: %v", err)
	}

	// Inicializamos el logger para evitar panics al llamar a logger.GetInstance()
	err = logger.Init(config.LogFile(), config.LogLevel())
	if err != nil {
		t.Fatalf("Error inicializando logger: %v", err)
	}

	// NOTA: Si tu paquete 'client' requiere una inicialización explícita, llámala aquí.
	// err = client.Init()
	// if err != nil {
	// 	t.Fatalf("Error inicializando client: %v", err)
	// }
}

func TestGetJMSQueuesHandler_Integration(t *testing.T) {
	// Opcional: Saltar el test si estamos en CI para evitar llamadas reales fallidas en pipelines
	if os.Getenv("CI") != "" {
		t.Skip("Saltando test de integración en entorno CI")
	}

	setupIntegrationTest(t)

	ctx := context.Background()
	input := server.JMSQueuesGetInput{}

	// Ejecutamos el handler real
	_, output, err := server.GetJMSQueuesHandler(ctx, nil, input)

	if err != nil {
		t.Fatalf("getJMSQueuesHandler devolvió un error inesperado: %v", err)
	}

	// --- AQUI PODREMOS USAR TUS CONSTANTES PARA VALIDAR ---
	t.Logf("Se recuperaron exitosamente %d colas JMS", len(output.Results))
	if len(output.Results) > 0 {
		t.Logf("Ejemplo de la primera cola obtenida: %+v", output.Results[0])
	}
}
