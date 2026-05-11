package client

import (
	"context"
	"fmt"
	"sync"
	"time"
	"strconv"

	"cpi-mcp-server/internal/appinfo"
	"cpi-mcp-server/internal/config"
	"cpi-mcp-server/internal/util/logger"
	"golang.org/x/oauth2/clientcredentials"
	"resty.dev/v3"
)

type EventMeshClient struct {
	*resty.Client
}

var (
	emInstance *EventMeshClient
	emOnce     sync.Once
)

func GetEventMeshInstance(ctx context.Context) (*EventMeshClient, error) {
	var err error
	emOnce.Do(func() {
		if config.EventMeshBaseURL() == nil || config.EventMeshTokenURL() == nil {
			err = fmt.Errorf("event mesh configuration is incomplete")
			return
		}

		timeout, _ := time.ParseDuration(strconv.Itoa(config.Timeout()) + "s")

		oauthConfig := &clientcredentials.Config{
			TokenURL:     config.EventMeshTokenURL().String(),
			ClientID:     config.EventMeshClientID(),
			ClientSecret: config.EventMeshClientSecret(),
		}

		httpClient := oauthConfig.Client(ctx)

		client := resty.NewWithClient(httpClient).
			SetContext(ctx).
			SetTimeout(timeout).
			SetBaseURL(config.EventMeshBaseURL().String()).
			SetHeaders(map[string]string{
				"Content-Type": "application/json",
				"User-Agent":   appinfo.ID(),
			})

		logger.GetInstance().Debug("Event Mesh API client initialized successfully")
		emInstance = &EventMeshClient{Client: client}
	})

	if err != nil {
		return nil, err
	}
	return emInstance, nil
}
