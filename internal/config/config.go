package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"cpi-mcp-server/internal/util/logger"
)

type Config struct {
	BaseURL        *url.URL        `mapstructure:"base_url"`
	TokenURL       *url.URL        `mapstructure:"token_url"`
	ClientID       string          `mapstructure:"client_id"`
	ClientSecret   string          `mapstructure:"client_secret"`
	MaxConcurrency int             `mapstructure:"max_concurrency"`
	Timeout        int             `mapstructure:"timeout"`
	Transport      Transport       `mapstructure:"transport"`
	Port           string          `mapstructure:"port"`
	LogLevel       logger.LogLevel `mapstructure:"log_level"`
	LogFile        string          `mapstructure:"log_file"`

	// Runtime Configuration (for testing)
	RuntimeBaseURL      *url.URL `mapstructure:"runtime_base_url"`
	RuntimeTokenURL     *url.URL `mapstructure:"runtime_token_url"`
	RuntimeClientID     string   `mapstructure:"runtime_client_id"`
	RuntimeClientSecret string   `mapstructure:"runtime_client_secret"`

	// Event Mesh Configuration
	EventMeshBaseURL      *url.URL `mapstructure:"event_mesh_base_url"`
	EventMeshTokenURL     *url.URL `mapstructure:"event_mesh_token_url"`
	EventMeshClientID     string   `mapstructure:"event_mesh_client_id"`
	EventMeshClientSecret string   `mapstructure:"event_mesh_client_secret"`

	// Advanced Event Mesh (AEM/Solace)
	AEMBaseURL  *url.URL `mapstructure:"aem_base_url"`
	AEMUsername string   `mapstructure:"aem_username"`
	AEMPassword string   `mapstructure:"aem_password"`

	BasicAuthUsername string          `mapstructure:"basic_auth_username"`
	BasicAuthPassword string          `mapstructure:"basic_auth_password"`
}

var (
	instance *Config
	once     sync.Once
)

type Transport string

const (
	TransportStdio Transport = "stdio"
	TransportHTTP  Transport = "http"
)

func Init() error {
	var initError error

	once.Do(func() {
		if exePath, err := os.Executable(); err == nil {
			envPath := filepath.Join(filepath.Dir(exePath), ".env")
			_ = godotenv.Load(envPath)
		}

		supportedConfigParams := []string{
			"base_url",
			"token_url",
			"client_id",
			"client_secret",
			"max_concurrency",
			"timeout",
			"transport",
			"port",
			"log_level",
			"log_file",
			"runtime_base_url",
			"runtime_token_url",
			"runtime_client_id",
			"runtime_client_secret",
			"event_mesh_base_url",
			"event_mesh_token_url",
			"event_mesh_client_id",
			"event_mesh_client_secret",
			"aem_base_url",
			"aem_username",
			"aem_password",
			"basic_auth_username",
			"basic_auth_password",
		}

		viper.SetEnvPrefix("mcp_cpi")
		viper.AutomaticEnv()

		for _, configParam := range supportedConfigParams {
			if err := viper.BindEnv(configParam); err != nil {
				initError = fmt.Errorf("failed to bind environment variable '%s': %v", configParam, err)

				return
			}
		}

		if err := viper.Unmarshal(&instance, viper.DecodeHook(composeDecodeHook())); err != nil {
			initError = fmt.Errorf("failed to unmarshal configuration: %v", err)

			return
		}

		if err := instance.checkRequired(); err != nil {
			initError = fmt.Errorf("required configuration parameters were not provided: %v", err)

			return
		}

		instance.setDefaults()
	})

	return initError
}

func BaseURL() *url.URL {
	return instance.BaseURL
}

func TokenURL() *url.URL {
	return instance.TokenURL
}

func ClientID() string {
	return instance.ClientID
}

func ClientSecret() string {
	return instance.ClientSecret
}

func MaxConcurrency() int {
	return instance.MaxConcurrency
}

func Timeout() int {
	return instance.Timeout
}

func ServerTransport() Transport {
	return instance.Transport
}

func ServerPort() string {
	return instance.Port
}

func LogFile() string {
	return instance.LogFile
}

func LogLevel() logger.LogLevel {
	return instance.LogLevel
}

// Runtime Getters
func RuntimeBaseURL() *url.URL {
	return instance.RuntimeBaseURL
}

func RuntimeTokenURL() *url.URL {
	return instance.RuntimeTokenURL
}

func RuntimeClientID() string {
	return instance.RuntimeClientID
}

func RuntimeClientSecret() string {
	return instance.RuntimeClientSecret
}

// Event Mesh Getters
func EventMeshBaseURL() *url.URL {
	return instance.EventMeshBaseURL
}

func EventMeshTokenURL() *url.URL {
	return instance.EventMeshTokenURL
}

func EventMeshClientID() string {
	return instance.EventMeshClientID
}

func EventMeshClientSecret() string {
	return instance.EventMeshClientSecret
}

// AEM Getters
func AEMBaseURL() *url.URL {
	return instance.AEMBaseURL
}

func AEMUsername() string {
	return instance.AEMUsername
}

func AEMPassword() string {
	return instance.AEMPassword
}

type vcapServices struct {
	Xsuaa []struct {
		Credentials struct {
			ClientID     string `json:"clientid"`
			ClientSecret string `json:"clientsecret"`
		} `json:"credentials"`
	} `json:"xsuaa"`
}

var (
	xsuaaUser string
	xsuaaPass string
	xsuaaOnce sync.Once
)

func loadXSUAACreds() {
	xsuaaOnce.Do(func() {
		vcap := os.Getenv("VCAP_SERVICES")
		if vcap == "" {
			return
		}
		var vs vcapServices
		if err := json.Unmarshal([]byte(vcap), &vs); err == nil && len(vs.Xsuaa) > 0 {
			xsuaaUser = vs.Xsuaa[0].Credentials.ClientID
			xsuaaPass = vs.Xsuaa[0].Credentials.ClientSecret
		}
	})
}

func BasicAuthUsername() string {
	if instance.BasicAuthUsername != "" {
		return instance.BasicAuthUsername
	}
	loadXSUAACreds()
	return xsuaaUser
}

func BasicAuthPassword() string {
	if instance.BasicAuthPassword != "" {
		return instance.BasicAuthPassword
	}
	loadXSUAACreds()
	return xsuaaPass
}

func (c *Config) checkRequired() error {
	missingConfigParams := make([]string, 0)

	if c.BaseURL == nil {
		missingConfigParams = append(missingConfigParams, "base_url")
	}

	if c.TokenURL == nil {
		missingConfigParams = append(missingConfigParams, "token_url")
	}

	if c.ClientID == "" {
		missingConfigParams = append(missingConfigParams, "client_id")
	}

	if c.ClientSecret == "" {
		missingConfigParams = append(missingConfigParams, "client_secret")
	}

	if len(missingConfigParams) > 0 {
		return fmt.Errorf("missing parameters: %s", strings.Join(missingConfigParams, ", "))
	}

	return nil
}

func (c *Config) setDefaults() {
	supportedTransports := []Transport{
		TransportStdio,
		TransportHTTP,
	}

	supportedLogLevels := []logger.LogLevel{
		logger.LogLevelNone,
		logger.LogLevelError,
		logger.LogLevelWarn,
		logger.LogLevelInfo,
		logger.LogLevelDebug,
	}

	const (
		defaultTimeout   = 60
		defaultTransport = TransportStdio
		defaultPort      = "8080"
		defaultLogLevel  = logger.LogLevelNone
		defaultLogFile   = "cpi-mcp-server.log"
	)

	DefaultMaxConcurrency := runtime.NumCPU()

	if c.MaxConcurrency <= 0 {
		c.MaxConcurrency = DefaultMaxConcurrency
	}

	if c.Timeout <= 0 {
		c.Timeout = defaultTimeout
	}

	if !slices.Contains(supportedTransports, c.Transport) {
		c.Transport = defaultTransport
	}

	if cfPort := os.Getenv("PORT"); cfPort != "" {
		c.Port = cfPort
	} else if c.Port == "" {
		c.Port = defaultPort
	} else {
		if port, err := strconv.Atoi(c.Port); err != nil || port < 1024 || port > 65535 {
			c.Port = defaultPort
		}
	}

	if !slices.Contains(supportedLogLevels, c.LogLevel) {
		c.LogLevel = defaultLogLevel
	}

	if c.LogFile == "" {
		c.LogFile = defaultLogFile
	}
}
