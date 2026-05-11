# Guía de Configuración y Ejecución: SAP CPI MCP Server con Gemini CLI

Sigue estos pasos para configurar tu entorno local y conectar el servidor MCP de SAP Cloud Integration con el modelo de lenguaje de Gemini mediante Gemini CLI.

## Paso 1: Instalar Go (Golang)
Para poder compilar y ejecutar el servidor MCP localmente, necesitas tener Go instalado en tu sistema.
1. Ve a la página oficial de descargas de Go: https://go.dev/doc/install
2. Descarga el instalador correspondiente a tu sistema operativo (Windows, macOS o Linux) y sigue las instrucciones de instalación.

## Paso 2: Instalar Node.js
Gemini CLI es una herramienta basada en Node.js, por lo que necesitas tenerlo instalado para poder usar el gestor de paquetes `npm`.
1. Ve a la página oficial de descargas de Node.js: https://nodejs.org/
2. Descarga la versión LTS (Recomendada) para tu sistema operativo e instálala.

## Paso 3: Instalar Gemini CLI
Gemini CLI será la interfaz de terminal (consola) que utilizaremos para chatear con el modelo de IA y que consumirá las herramientas de nuestro servidor MCP.
1. Visita la página oficial para ver las instrucciones: https://geminicli.com/
2. Abre tu terminal e instálalo globalmente ejecutando el siguiente comando: 
   `npm install -g geminicli`

## Paso 4: Obtener tu API Key en Google AI Studio
Para que Gemini CLI funcione, necesitas credenciales de acceso a los modelos de Google.
1. Inicia sesión en Google AI Studio: https://aistudio.google.com/projects
2. Crea un nuevo proyecto si no tienes uno.
3. Ve a la sección de API Keys: https://aistudio.google.com/api-keys
4. Genera una nueva **API Key** y cópiala (te la pedirá Gemini CLI la primera vez que lo inicies o al configurarlo).

## Paso 5: Configurar el archivo `settings.json` de Gemini CLI
Ahora debemos decirle a Gemini CLI qué modelo usar y dónde encontrar nuestro servidor MCP de SAP CPI.
1. Localiza la carpeta oculta `.gemini` en tu directorio de usuario (por ejemplo, `C:\Users\TuUsuario\.gemini\`).
2. Abre o crea el archivo `settings.json` y pega la siguiente configuración. 

> ⚠️ **IMPORTANTE:** Asegúrate de actualizar las rutas locales (`command` y `MCP_CPI_LOG_FILE`) para que apunten a la ubicación real del ejecutable en tu computadora, y reemplaza los valores de configuración con los de tu tenant de SAP CPI.

```json
{
  "security": {
    "auth": {
      "selectedType": "gemini-api-key"
    }
  },
  "mcpServers": {
    "avvale_sandbox_local_mcp": {
      "command": "C:\\Users\\MMZ\\Desktop\\Avvale\\005 - Tools\\CloudIntegrationMCP\\cpi-mcp-server\\cpi-mcp-server.exe",
      "env": {
        "MCP_CPI_BASE_URL": "https://integration-suite-0id15q77.it-cpi024.cfapps.eu10-002.hana.ondemand.com/api/v1",
        "MCP_CPI_TOKEN_URL": "https://integration-suite-0id15q77.authentication.eu10.hana.ondemand.com/oauth/token",
        "MCP_CPI_CLIENT_ID": "sb-ca27f97f-85c1-4f3c-aec1-921e8bd07fdd!b239401|it!b182722",
        "MCP_CPI_CLIENT_SECRET": "MCP_CPI_CLIENT_SECRET: f2e11957-af50-4969-86b2-eae1dce25690$HZGMeaGoPITXkZs5fUEmBMre5rtI7zjQEAiPCz0tbbk=",
        "MCP_CPI_MAX_CONCURRENCY": "1",
        "MCP_CPI_TIMEOUT": "120",
        "MCP_CPI_TRANSPORT": "stdio",
        "MCP_CPI_LOG_LEVEL": "debug",
        "MCP_CPI_LOG_FILE": "C:\\Users\\MMZ\\Desktop\\Avvale\\005 - Tools\\CloudIntegrationMCP\\cpi-mcp-server.log",
        "MCP_CPI_RUNTIME_BASE_URL": "https://integration-suite-0id15q77.it-cpi024-rt.cfapps.eu10-002.hana.ondemand.com",
        "MCP_CPI_RUNTIME_TOKEN_URL": "MCP_CPI_RUNTIME_TOKEN_URL: https://integration-suite-0id15q77.authentication.eu10.hana.ondemand.com/oauth/token",
        "MCP_CPI_RUNTIME_CLIENT_ID": "sb-dedb0c87-c992-46bd-91af-52a60f770933!b239401|it-rt-integration-suite-0id15q77!b182722",
        "MCP_CPI_RUNTIME_CLIENT_SECRET": "208b8ab1-7c09-42f3-be6f-bdf18024383c$gG8IcAX5LbeOzF7c1g5IKvU5hDOoCnkbYFMa8oj-TGQ=",
        "MCP_CPI_EVENT_MESH_BASE_URL": "https://int-is-dev-jc5kwr6u.it-cpi033-rt.cfapps.eu10-005.hana.ondemand.com",
        "MCP_CPI_EVENT_MESH_TOKEN_URL": "https://integration-suite-0id15q77.authentication.eu10.hana.ondemand.com/oauth/token",
        "MCP_CPI_EVENT_MESH_CLIENT_ID": "sb-DB02C2AB-5847-4CB1-BDEC-789B76ECE326-b72d67d5-b1ac-409e-a451-92f2790427e6!b239401|eventing-xsuaa-broker!b486577",
        "MCP_CPI_EVENT_MESH_CLIENT_SECRET": "df1540fe-40c5-48a6-af64-56d6944b8dad$TaY3lsHRHY7B-5_Vq8yGXoeg6hCtW4NeWsOYVh_1o8c="
      }
    }
  },
  "model": {
    "name": "gemini-2.5-flash-lite"
  }
}
```

## Paso 6: Iniciar Gemini CLI y verificar la conexión
Una vez guardada la configuración, abre tu terminal (Símbolo del sistema, PowerShell o Bash) y ejecuta los siguientes comandos dentro de Gemini CLI:

1. **Inicia la aplicación:**
   Abre la interfaz del chat con el comando `gemini`.
   
2. **Verifica el modelo activo:**
   En el chat, escribe `/model`. Debería confirmarte que estás usando `gemini-2.5-flash-lite`.

3. **Verifica la conexión del servidor MCP:**
   En el chat, escribe `/mcp list`. Debería aparecer en la lista tu servidor llamado `avvale_sandbox_local_mcp` con estado "Conectado" (Connected) y mostrarte todas las herramientas disponibles.

## Paso 7: ¡Empezar a interactuar!
¡Todo listo! Ahora puedes pedirle a Gemini cosas en lenguaje natural relacionadas con tu tenant de SAP CPI. Por ejemplo, simplemente escríbele en el chat:

> *"¿Cuáles son los paquetes de integración que tengo en mi tenant?"* 

o 

> *"Busca si hay algún mensaje fallido en el último día y dime cuál fue el error."*

El modelo usará automáticamente el ejecutable en segundo plano para consultar tu SAP CPI y darte una respuesta detallada.

## Paso 8:  Ejemplos de Prompts Avanzados

#### INFORME TENANT
Quiero un informe del tenant. 
- Un apartado con un informe de TODOS los mensajes del tenant de las ultimas 24 horas
	- Saber cuantos mensajes se han procesado, una clasificacion por nombre de interface y estado.
	- Los tipos de errores de cada interface y numero de ocurrencias de cada uno.
- Un apartado con un informe de las colas JMS del tenant
- Un apartado con un informe de los datastores del tenant
- Un informe de anomalias de los trazas HTTP de las ultimas 24 horas

#### ANALISIS FAILED MESSAGE
Quiero que investigues el error en este mensaje de mi tenant con CorrelationID: AGnwlmi-UBrwnM1tI_69Iq88w4Je. 
- Busca el mensaje, la cadena de ejecuciones, el error, el motivo, los adjuntos del mensaje.
- Infiere el iflow afectado desde el MPL, descarga el iflow(s) que veas necesario para analizar el error.
- Con toda esta informacion dame un analisis completo del fallo.

#### CONFIGURACION DE UN IFLOW
Lista los parametros de configuracion del iflow Avvale_-_SAP_Integration_Suite_-_SAP_PO_Monitor_-_SPLUNK en su version 'active'.

#### GENERA UNA NUEVA VERSION DE UN IFLOW
Haz un undeploy del iflow eu.mmz.jms.queue.economy.dynamic.dispatcher.dlq 1.0.0.
- Valida que la version de este iflow en diseño sea valida y no contenga errores.
- Despues genera una nueva version de este iflow ahora con version 1.0.0.AgentCheckOK.
- Recupera los parametros de configuracion de este iflow, comprueba que estan informados.
- Finalmente despliega la nueva version de este iflow y pon el MPL Log Level en modo TRACE.
> *Works!*

#### ANALISIS + CORRECCION DE ERROR
Quiero que investigues el error en este mensaje de mi tenant con CorrelationID: AGnwlmi-UBrwnM1tI_69Iq88w4Je
- Busca el mensaje, la cadena de ejecuciones, el error, el motivo, los adjuntos del mensaje.
- Infiere el iflow afectado desde el MPL, descarga el iflow(s) que veas necesario para analizar el error.
- Busca una solucion al error y hazme una propuesta.
- Finalmente actualiza el recurso necesario dentro del iflow o el parametro de configuracion que veas necesario.
- Despues genera una nueva version de este iflow ahora con version 1.0.0.AgentFix.
- Comprueba que la version de este iflow en diseño sea válida y no contenga errores.
- Despues genera una nueva version de este iflow ahora con version 1.0.0.AgentFixOK.
- Recupera los parámetros de configuración de este iflow, comprueba que estan informados.
- Finalmente despliega la nueva version de este iflow y pon el MPL Log Level en modo TRACE.
> *Works!*

#### EXTRACT VALUE MAPPINGS
Descarga y lee el contenido del Value Mapping `Common_-_Error_Notification_VM` en su versión `1.1.3`.
- Busca en el XML qué agencias, esquemas y grupos de variables están definidos.
- Dime cuál es el valor configurado de `EMAIL|RECIPIENTS` para el caso en el que el `IFLOW|NAME` sea `DEFAULT`.
> *Works!*
