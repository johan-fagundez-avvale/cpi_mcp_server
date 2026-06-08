package client

import (
	"context"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

type KeystoreEntry struct {
	Alias          string `json:"Alias"`
	Hexalias       string      `json:"Hexalias"`
	KeyType        string      `json:"KeyType"`
	KeySize        interface{} `json:"KeySize"`
	ValidNotBefore string      `json:"ValidNotBefore"`
	ValidNotAfter  string      `json:"ValidNotAfter"`
}

// GetKeystoreEntries retrieves all keystore entries.
func GetKeystoreEntries(ctx context.Context) ([]KeystoreEntry, error) {
	type responseBody struct {
		Data struct {
			Results []KeystoreEntry `json:"results"`
		} `json:"d"`
	}

	request := GetInstance(ctx).R().
		SetURL("KeystoreEntries").
		SetResult(&responseBody{})

	response, err := Get(request)
	if err != nil {
		logger.GetInstance().Error(fmt.Sprintf("Failed to retrieve keystore entries: %v", err))
		return nil, fmt.Errorf("failed to retrieve keystore entries: %w", err)
	}

	return response.Result().(*responseBody).Data.Results, nil
}
