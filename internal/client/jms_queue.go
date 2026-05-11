package client

import (
	"context"
	"errors"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

// Queues retrieves all JMS queues from the CPI tenant.
func Queues(ctx context.Context) ([]Queue, error) {
	type responseBody struct {
		Data struct {
			Results []Queue `json:"results"`
		} `json:"d"`
	}

	request := GetInstance(ctx).R().
		SetURL("Queues").
		SetResult(&responseBody{})

	response, err := Get(request)
	if err != nil {
		logger.GetInstance().Error(fmt.Sprintf("Failed to retrieve JMS queues: %v", err))
		return nil, fmt.Errorf("failed to retrieve JMS queues: %w", err)
	}

	return response.Result().(*responseBody).Data.Results, nil
}

// QueueArtifacts retrieves artifacts for a specific JMS queue.
func QueueArtifacts(ctx context.Context, queueName string) ([]JMSArtifact, error) {
	type responseBody struct {
		Data struct {
			Results []JMSArtifact `json:"results"`
		} `json:"d"`
	}

	request := GetInstance(ctx).R().
		SetPathParam("queueName", queueName).
		SetURL("Queues('{queueName}')/Artifacts").
		SetResult(&responseBody{})

	response, err := Get(request)
	if err != nil {
		// It's possible for a queue to have no artifacts, which might result in a 404 or an empty array.
		// For now, treat any error as a failure to retrieve, but we could refine this.
		logger.GetInstance().Warn(fmt.Sprintf("Failed to retrieve artifacts for queue '%s': %v", queueName, err))
		return nil, fmt.Errorf("failed to retrieve artifacts for queue '%s': %w", queueName, err)
	}

	artifacts := response.Result().(*responseBody).Data.Results
	for i := range artifacts {
		artifacts[i].QueueName = queueName // Add the queue name to the artifact for easier handling
	}

	return artifacts, nil
}

// QueuesWithArtifacts retrieves all JMS queues and their associated artifacts.
func QueuesWithArtifacts(ctx context.Context) ([]Queue, []JMSArtifact, error) {
	queues, err := Queues(ctx)
	if err != nil {
		return nil, nil, err
	}

	queueNames := make([]string, len(queues))
	for i, q := range queues {
		queueNames[i] = q.Name
	}

	allArtifacts, errs, sysErr := Run(ctx, queueNames, QueueArtifacts)
	if sysErr != nil {
		return nil, nil, fmt.Errorf("failed to retrieve queue artifacts due to system error: %w", sysErr)
	}
	// We might have individual errors for some queues but still get results for others.
	// Decide how to handle errs if not all artifacts are fetched. For now, we'll return all found artifacts.
	if len(errs) > 0 {
		logger.GetInstance().Warn(fmt.Sprintf("Encountered errors while retrieving some queue artifacts: %v", errors.Join(errs...)))
	}

	return queues, allArtifacts, nil
}
