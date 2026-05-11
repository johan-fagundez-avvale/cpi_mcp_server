package client

import (
	"context"
	"fmt"
	"time"

	"cpi-mcp-server/internal/util/logger"
)

type MessageProcessingLogAttachment struct {
	Id          string `json:"Id"`
	MessageGuid string `json:"MessageGuid"`
	Name        string `json:"Name"`
	ContentType string `json:"ContentType"`
	PayloadSize string `json:"PayloadSize"`
}

func MessageProcessingLogs(ctx context.Context, filter string) ([]MessageProcessingLog, error) {
	type responseBody struct {
		Data struct {
			Results []MessageProcessingLog `json:"results"`
		} `json:"d"`
	}

	request := GetInstance(ctx).R().
		SetURL("MessageProcessingLogs?$expand=CustomHeaderProperties").
		SetResult(&responseBody{})

	if filter != "" {
		request.SetQueryParam("$filter", filter)
	}

	logger.GetInstance().Debug(fmt.Sprintf("Retrieving message processing logs with URL: %s, filter: %s", request.URL, filter))
	response, err := Get(request)
	if err != nil {
		logger.GetInstance().Error(fmt.Sprintf("Failed to retrieve message processing logs: %v", err))
		return nil, fmt.Errorf("failed to retrieve message processing logs: %w", err)
	}

	logger.GetInstance().Debug(fmt.Sprintf("Message processing logs retrieved successfully: %d logs found", len(response.Result().(*responseBody).Data.Results)))
	return response.Result().(*responseBody).Data.Results, nil
}

func MessageProcessingLogError(ctx context.Context, messageGuid string) (string, error) {
	request := GetInstance(ctx).R().
		SetPathParam("messageGuid", messageGuid).
		SetURL("MessageProcessingLogs('{messageGuid}')/ErrorInformation/$value")

	response, err := Get(request)
	if err != nil {
		logger.GetInstance().Error(fmt.Sprintf("Failed to retrieve error information for message %s: %v", messageGuid, err))
		return "", fmt.Errorf("failed to retrieve error information: %w", err)
	}

	return response.String(), nil
}

func MessageProcessingLogAttachments(ctx context.Context, messageGuid string) ([]MessageProcessingLogAttachment, error) {
	type responseBody struct {
		Data struct {
			Results []MessageProcessingLogAttachment `json:"results"`
		} `json:"d"`
	}

	request := GetInstance(ctx).R().
		SetPathParam("messageGuid", messageGuid).
		SetURL("MessageProcessingLogs('{messageGuid}')/Attachments").
		SetResult(&responseBody{})

	response, err := Get(request)
	if err != nil {
		logger.GetInstance().Error(fmt.Sprintf("Failed to retrieve attachments for message %s: %v", messageGuid, err))
		return nil, fmt.Errorf("failed to retrieve message processing log attachments: %w", err)
	}
	return response.Result().(*responseBody).Data.Results, nil
}

func MessageProcessingLogAttachmentContent(ctx context.Context, attachmentId string) (string, error) {
	request := GetInstance(ctx).R().
		SetPathParam("attachmentId", attachmentId).
		SetURL("MessageProcessingLogAttachments('{attachmentId}')/$value")

	response, err := Get(request)
	if err != nil {
		logger.GetInstance().Error(fmt.Sprintf("Failed to retrieve attachment content for id %s: %v", attachmentId, err))
		return "", fmt.Errorf("failed to retrieve attachment content: %w", err)
	}

	return response.String(), nil
}

func GetIDsByCustomHeader(ctx context.Context, name, value string) (string, string, error) {
	type customHeaderResult struct {
		Name string `json:"Name"`
		Value string `json:"Value"`
		Log  MessageProcessingLog `json:"Log"`
	}
	type responseBody struct {
		Data struct {
			Results []customHeaderResult `json:"results"`
		} `json:"d"`
	}

	filter := fmt.Sprintf("Name eq '%s' and Value eq '%s'", name, value)
	
	// Polling loop
	for i := 0; i < 5; i++ {
		logger.GetInstance().Debug(fmt.Sprintf("Attempt %d: Searching for Custom Header %s=%s", i+1, name, value))
		
		request := GetInstance(ctx).R().
			SetURL("MessageProcessingLogCustomHeaderProperties").
			SetQueryParam("$filter", filter).
			SetQueryParam("$expand", "Log").
			SetResult(&responseBody{})

		response, err := Get(request)
		if err == nil && response.IsSuccess() {
			results := response.Result().(*responseBody).Data.Results
			if len(results) > 0 {
				log := results[0].Log
				if log.MessageGuid != "" {
					return log.MessageGuid, log.CorrelationId, nil
				}
			}
		}

		select {
		case <-ctx.Done():
			return "", "", ctx.Err()
		case <-time.After(1 * time.Second):
		}
	}

	return "", "", fmt.Errorf("could not find MPL for custom header %s=%s", name, value)
}

func GetCorrelationIDByMessageID(ctx context.Context, messageGuid string) (string, error) {
	// CPI might take a moment to persist the log. We retry up to 5 times.
	for i := 0; i < 5; i++ {
		logger.GetInstance().Debug(fmt.Sprintf("Attempt %d: Fetching CorrelationId for MessageGuid %s", i+1, messageGuid))
		
		logs, err := MessageProcessingLogs(ctx, fmt.Sprintf("MessageGuid eq '%s'", messageGuid))
		if err == nil && len(logs) > 0 {
			if logs[0].CorrelationId != "" {
				return logs[0].CorrelationId, nil
			}
		}
		
		// Wait 1 second before next attempt
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(1 * time.Second):
		}
	}
	
	return "", fmt.Errorf("CorrelationId not found for MessageGuid %s after retries", messageGuid)
}
