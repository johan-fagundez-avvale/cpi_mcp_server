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
	"resty.dev/v3"
)

type AEMClient struct {
	*resty.Client
}

var (
	aemInstance *AEMClient
	aemOnce     sync.Once
)

func GetAEMInstance(ctx context.Context) (*AEMClient, error) {
	var err error
	aemOnce.Do(func() {
		if config.AEMBaseURL() == nil {
			err = fmt.Errorf("AEM configuration is incomplete (missing BaseURL)")
			return
		}

		timeout, _ := time.ParseDuration(strconv.Itoa(config.Timeout()) + "s")

		client := resty.New().
			SetContext(ctx).
			SetTimeout(timeout).
			SetBaseURL(config.AEMBaseURL().String()).
			SetHeaders(map[string]string{
				"Content-Type": "application/json",
				"User-Agent":   appinfo.ID(),
			}).
			SetBasicAuth(config.AEMUsername(), config.AEMPassword())

		logger.GetInstance().Debug("AEM (Solace) API client initialized successfully")
		aemInstance = &AEMClient{Client: client}
	})

	if err != nil {
		return nil, err
	}
	return aemInstance, nil
}
