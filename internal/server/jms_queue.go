package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type JMSQueuesGetInput struct{}

type JMSQueuesOutput struct {
	Results []JMSQueue `json:"results"`
}

func getJMSQueuesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_jms_queues",
		Description: "Get all JMS queues, their number of enqueued messages, and related artifacts.",
	}
}

func GetJMSQueuesHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ JMSQueuesGetInput,
) (
	*mcp.CallToolResult,
	JMSQueuesOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool get_jms_queues")

	queues, artifacts, err := client.QueuesWithArtifacts(ctx)
	if err != nil {
		return nil, JMSQueuesOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("JMS queues found: %d", len(queues)))

	serverQueues := make([]JMSQueue, len(queues))
	for i, q := range queues {
		serverQueues[i] = convertJMSQueue(q, artifacts)
	}

	// Sort queues by name for consistent output
	// TODO: Implement sorting if needed, e.g., using slices.SortFunc

	logger.GetInstance().Debug("JMS queues and their artifacts retrieved successfully")

	return nil, JMSQueuesOutput{Results: serverQueues}, nil
}
