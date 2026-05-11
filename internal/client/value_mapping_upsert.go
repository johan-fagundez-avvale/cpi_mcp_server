package client

import (
	"context"
	"fmt"
	"strings"

	"cpi-mcp-server/internal/util/logger"
)

type UpsertValueMappingInput struct {
	ID           string `json:"id"`
	Version      string `json:"version"`
	SrcAgency    string `json:"srcAgency"`
	SrcId        string `json:"srcId"`
	TgtAgency    string `json:"tgtAgency"`
	TgtId        string `json:"tgtId"`
	SrcValue     string `json:"srcValue"`
	TgtValue     string `json:"tgtValue"`
	IsConfigured string `json:"isConfigured"`
}

func UpsertValueMapping(ctx context.Context, input UpsertValueMappingInput) error {
	logger.GetInstance().Debug(fmt.Sprintf("Upserting value mapping entry for ID: %s, Version: %s", input.ID, input.Version))

	request := GetInstance(ctx).R().
		SetQueryParam("Id", fmt.Sprintf("'%s'", strings.ReplaceAll(input.ID, "'", "''"))).
		SetQueryParam("Version", fmt.Sprintf("'%s'", strings.ReplaceAll(input.Version, "'", "''"))).
		SetQueryParam("SrcAgency", fmt.Sprintf("'%s'", strings.ReplaceAll(input.SrcAgency, "'", "''"))).
		SetQueryParam("SrcId", fmt.Sprintf("'%s'", strings.ReplaceAll(input.SrcId, "'", "''"))).
		SetQueryParam("TgtAgency", fmt.Sprintf("'%s'", strings.ReplaceAll(input.TgtAgency, "'", "''"))).
		SetQueryParam("TgtId", fmt.Sprintf("'%s'", strings.ReplaceAll(input.TgtId, "'", "''"))).
		SetQueryParam("SrcValue", fmt.Sprintf("'%s'", strings.ReplaceAll(input.SrcValue, "'", "''"))).
		SetQueryParam("TgtValue", fmt.Sprintf("'%s'", strings.ReplaceAll(input.TgtValue, "'", "''"))).
		SetQueryParam("IsConfigured", strings.ReplaceAll(input.IsConfigured, "'", "''")).
		SetURL("UpsertValMaps")

	_, err := Post(request)
	if err != nil {
		return fmt.Errorf("failed to upsert value mapping entry for '%s': %w", input.ID, err)
	}

	logger.GetInstance().Debug(fmt.Sprintf("Successfully upserted value mapping entry for ID: %s", input.ID))
	return nil
}
