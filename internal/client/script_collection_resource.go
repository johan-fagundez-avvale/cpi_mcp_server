package client

import (
	"context"
	"encoding/base64"
	"fmt"

	"cpi-mcp-server/internal/util/logger"
)

func UpdateScriptCollectionDesigntimeArtifactResource(ctx context.Context, id, version, name, resourceType, content string) error {
	logger.GetInstance().Debug(fmt.Sprintf("Updating resource '%s' of type '%s' for script collection '%s' (version: %s)", name, resourceType, id, version))

	encodedContent := base64.StdEncoding.EncodeToString([]byte(content))

	payload := map[string]string{
		"ResourceContent": encodedContent,
	}

	request := GetInstance(ctx).R().
		SetPathParam("id", id).
		SetPathParam("version", version).
		SetPathParam("name", name).
		SetPathParam("type", resourceType).
		SetBody(payload).
		SetURL("ScriptCollectionDesigntimeArtifacts(Id='{id}',Version='{version}')/$links/Resources(Name='{name}',ResourceType='{type}')")

	_, err := Put(request)
	if err != nil {
		return fmt.Errorf("failed to update resource: %w", err)
	}

	return nil
}
