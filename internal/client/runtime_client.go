package client

import (
	"context"
	"fmt"
	"sync"
	"time"
	"strconv"

	"github.com/google/uuid"
	"cpi-mcp-server/internal/appinfo"
	"cpi-mcp-server/internal/config"
	"cpi-mcp-server/internal/util/logger"
	"golang.org/x/oauth2/clientcredentials"
	"resty.dev/v3"
)

type RuntimeClient struct {
	*resty.Client
}

var (
	runtimeInstance *RuntimeClient
	runtimeOnce     sync.Once
)

const (
	HeaderCorrelationID = "agenttestcorrelationid"
	HeaderSapMplID      = "sap_messageprocessinglogid"
)

func GetRuntimeInstance(ctx context.Context) (*RuntimeClient, error) {
	var err error
	runtimeOnce.Do(func() {
		if config.RuntimeBaseURL() == nil || config.RuntimeTokenURL() == nil {
			err = fmt.Errorf("runtime configuration is incomplete (missing BaseURL or TokenURL)")
			return
		}

		timeout, _ := time.ParseDuration(strconv.Itoa(config.Timeout()) + "s")

		oauthConfig := &clientcredentials.Config{
			TokenURL:     config.RuntimeTokenURL().String(),
			ClientID:     config.RuntimeClientID(),
			ClientSecret: config.RuntimeClientSecret(),
		}

		httpClient := oauthConfig.Client(ctx)

		client := resty.NewWithClient(httpClient).
			SetContext(ctx).
			SetTimeout(timeout).
			SetBaseURL(config.RuntimeBaseURL().String()).
			SetHeaders(map[string]string{
				"Accept":     "application/json",
				"User-Agent": appinfo.ID(),
			})

		// Middleware to inject correlation ID if not present
		client.AddRequestMiddleware(func(c *resty.Client, req *resty.Request) error {
			if req.Header.Get(HeaderCorrelationID) == "" {
				newID := uuid.New().String()
				req.Header.Set(HeaderCorrelationID, newID)
				logger.GetInstance().Debug(fmt.Sprintf("Injected auto-generated correlation ID: %s", newID))
			}
			return nil
		})

		logger.GetInstance().Debug("Runtime API client initialized successfully")
		runtimeInstance = &RuntimeClient{Client: client}
	})

	if err != nil {
		return nil, err
	}
	if runtimeInstance == nil {
		return nil, fmt.Errorf("runtime client initialization failed")
	}

	return runtimeInstance, nil
}
