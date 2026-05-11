package client

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"cpi-mcp-server/internal/appinfo"
	"cpi-mcp-server/internal/config"
	"cpi-mcp-server/internal/util/logger"
	"golang.org/x/oauth2/clientcredentials"
	"resty.dev/v3"
)

type Client struct {
	*resty.Client
	csrfToken string
	csrfMutex sync.Mutex
}

var (
	instance *Client
	once     sync.Once
)

func GetInstance(ctx context.Context) *Client {
	once.Do(func() {
		timeout, _ := time.ParseDuration(strconv.Itoa(config.Timeout()) + "s")

		logger.GetInstance().Debug("Initializing API client with the following configuration: ")
		logger.GetInstance().Debug("BaseURL: " + config.BaseURL().String())
		logger.GetInstance().Debug("TokenURL: " + config.TokenURL().String())
		logger.GetInstance().Debug("ClientID: " + config.ClientID())
		logger.GetInstance().Debug("ClientSecret: " + config.ClientSecret())
		logger.GetInstance().Debug("Timeout: " + timeout.String())

		oauthConfig := &clientcredentials.Config{
			TokenURL:     config.TokenURL().String(),
			ClientID:     config.ClientID(),
			ClientSecret: config.ClientSecret(),
		}

		httpClient := oauthConfig.Client(ctx)

		logger.GetInstance().Debug("OAuth2 client credentials flow configured successfully")

		client := resty.NewWithClient(httpClient).
			SetContext(ctx).
			SetTimeout(timeout).
			SetBaseURL(config.BaseURL().String()).
			SetHeaders(map[string]string{
				"Accept":     "application/json",
				"User-Agent": appinfo.ID(),
			})

		logger.GetInstance().Debug("API client initialized successfully")

		instance = &Client{Client: client}
	})

	return instance
}

func Get(request *resty.Request) (*resty.Response, error) {
	response, err := request.
		SetMethod(resty.MethodGet).
		Send()
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	if response.IsError() {
		return nil, fmt.Errorf("failed to complete API request: response status: %s", response.Status())
	}

	return response, nil
}

func Post(request *resty.Request) (*resty.Response, error) {
	client := GetInstance(request.Context())
	if err := client.ensureCSRFToken(request.Context()); err != nil {
		return nil, err
	}

	request.SetHeader("X-CSRF-Token", client.csrfToken)

	response, err := request.
		SetMethod(resty.MethodPost).
		Send()
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	if response.IsError() {
		return nil, fmt.Errorf("failed to complete API request: response status: %s, body: %s", response.Status(), response.String())
	}

	return response, nil
}

func Put(request *resty.Request) (*resty.Response, error) {
	client := GetInstance(request.Context())
	if err := client.ensureCSRFToken(request.Context()); err != nil {
		return nil, err
	}

	request.SetHeader("X-CSRF-Token", client.csrfToken)

	response, err := request.
		SetMethod(resty.MethodPut).
		Send()
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	if response.IsError() {
		return nil, fmt.Errorf("failed to complete API request: response status: %s, body: %s", response.Status(), response.String())
	}

	return response, nil
}

func Delete(request *resty.Request) (*resty.Response, error) {
	client := GetInstance(request.Context())
	if err := client.ensureCSRFToken(request.Context()); err != nil {
		return nil, err
	}

	request.SetHeader("X-CSRF-Token", client.csrfToken)

	response, err := request.
		SetMethod(resty.MethodDelete).
		Send()
	if err != nil {
		return nil, fmt.Errorf("failed to call API: %w", err)
	}

	if response.IsError() {
		return nil, fmt.Errorf("failed to complete API request: response status: %s, body: %s", response.Status(), response.String())
	}

	return response, nil
}

func (c *Client) ensureCSRFToken(ctx context.Context) error {
	c.csrfMutex.Lock()
	defer c.csrfMutex.Unlock()

	if c.csrfToken != "" {
		return nil
	}

	logger.GetInstance().Debug("Fetching CSRF token...")
	resp, err := c.R().SetContext(ctx).SetHeader("X-CSRF-Token", "Fetch").Get("/")
	if err != nil {
		return fmt.Errorf("failed to fetch CSRF token: %w", err)
	}
	token := resp.Header().Get("X-CSRF-Token")
	if token == "" {
		return fmt.Errorf("CSRF token not found in response header")
	}
	c.csrfToken = token
	logger.GetInstance().Debug("Successfully fetched CSRF token")
	return nil
}
