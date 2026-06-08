package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"cpi-mcp-server/internal/client"
	"cpi-mcp-server/internal/util/logger"
)

type KeystoreEntriesGetInput struct{}

type KeystoreEntriesOutput struct {
	Results []KeystoreEntry `json:"results"`
}

func getKeystoreEntriesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_keystore_entries",
		Description: "Get all keystore entries, including their aliases, key types, key sizes, and validity details.",
	}
}

func GetKeystoreEntriesHandler(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ KeystoreEntriesGetInput,
) (
	*mcp.CallToolResult,
	KeystoreEntriesOutput,
	error,
) {
	logger.GetInstance().Debug("executing tool get_keystore_entries")

	entries, err := client.GetKeystoreEntries(ctx)
	if err != nil {
		return nil, KeystoreEntriesOutput{}, err
	}

	logger.GetInstance().Debug(fmt.Sprintf("keystore entries found: %d", len(entries)))

	serverEntries := make([]KeystoreEntry, len(entries))
	for i, entry := range entries {
		serverEntries[i] = convertKeystoreEntry(entry)
	}

	logger.GetInstance().Debug("keystore entries retrieved successfully")

	return nil, KeystoreEntriesOutput{Results: serverEntries}, nil
}
