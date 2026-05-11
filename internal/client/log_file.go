package client

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
)

// GetLogFiles retrieves a list of log files, optionally filtered.
func GetLogFiles(ctx context.Context, filter string) ([]LogFile, error) {
	type responseBody struct {
		Data struct {
			Results []LogFile `json:"results"`
		} `json:"d"`
	}

	request := GetInstance(ctx).R().
		SetURL("LogFiles").
		SetResult(&responseBody{})

	if filter != "" {
		request.SetQueryParam("$filter", filter)
	}

	response, err := Get(request)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve log files: %w", err)
	}

	return response.Result().(*responseBody).Data.Results, nil
}

// DownloadLogFileContent downloads and decompresses the content of a specific log file.
func DownloadLogFileContent(ctx context.Context, name, application string) (string, error) {
	url := fmt.Sprintf("LogFiles(Name='%s',Application='%s')/$value", name, application)

	request := GetInstance(ctx).R().
		SetURL(url).
		SetDoNotParseResponse(true) // We need the raw gzipped body

	response, err := Get(request)
	if err != nil {
		return "", fmt.Errorf("failed to download log file '%s': %w", name, err)
	}

	if response.StatusCode() != 200 {
		return "", fmt.Errorf("failed to download log file '%s', unexpected status code: %d, body: %s", name, response.StatusCode(), response.String())
	}

	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body for log file '%s': %w", name, err)
	}

	gzipReader, err := gzip.NewReader(io.NopCloser(bytes.NewReader(bodyBytes)))
	if err != nil {
		return "", fmt.Errorf("failed to create gzip reader for log file '%s': %w", name, err)
	}
	defer gzipReader.Close()

	uncompressedData, err := io.ReadAll(gzipReader)
	if err != nil {
		return "", fmt.Errorf("failed to decompress log file '%s': %w", name, err)
	}

	// Try to optimize and aggregate the response if it's an HTTP access log
	aggregated, aggErr := aggregateHTTPLogs(string(uncompressedData))
	if aggErr == nil {
		return aggregated, nil
	}

	return string(uncompressedData), nil
}

func aggregateHTTPLogs(rawLogs string) (string, error) {
	lines := strings.Split(rawLogs, "\n")
	re := regexp.MustCompile(`^\S+\s+\(([^)]+)\).*?\[(.*?)\]\s+"[A-Z]+\s+([^\s]+)\s+HTTP[^"]*"\s+(\d{3})`)

	var dateFrom, dateTo string
	endpoints := make(map[string]map[string]interface{})
	ipSets := make(map[string]map[string]bool)

	matchedCount := 0

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.Contains(line, "(redacted)") {
			continue
		}

		matches := re.FindStringSubmatch(line)
		if len(matches) == 5 {
			matchedCount++
			callerIP := matches[1]
			date := matches[2]
			endpoint := matches[3]
			status := matches[4]

			if dateFrom == "" {
				dateFrom = date
			}
			dateTo = date

			if endpoints[endpoint] == nil {
				endpoints[endpoint] = make(map[string]interface{})
				ipSets[endpoint] = make(map[string]bool)
			}

			statusKey := status
			if strings.HasPrefix(status, "2") {
				statusKey = "2XX"
			}

			count, _ := endpoints[endpoint][statusKey].(int)
			endpoints[endpoint][statusKey] = count + 1

			ipSets[endpoint][callerIP] = true
		}
	}

	if matchedCount == 0 {
		return "", fmt.Errorf("no HTTP log lines matched")
	}

	for ep, ipSet := range ipSets {
		var ips []string
		for ip := range ipSet {
			ips = append(ips, ip)
		}
		sort.Strings(ips)
		endpoints[ep]["callerIPs"] = ips
	}

	results := make(map[string]interface{})
	if dateFrom != "" {
		results["dateFrom"] = dateFrom
		results["dateTo"] = dateTo
	}

	for ep, stats := range endpoints {
		results[ep] = stats
	}

	finalOutput := map[string]interface{}{
		"results": results,
	}

	b, err := json.MarshalIndent(finalOutput, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}
