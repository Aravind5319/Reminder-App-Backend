package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"openruntimes/handler/internal/config"
)

var resolvedCollectionCache sync.Map

func resolveCollectionID(cfg *config.Config, configuredID string, targetNames ...string) (string, error) {
	trimmed := strings.TrimSpace(configuredID)
	if trimmed != "" {
		return trimmed, nil
	}

	if len(targetNames) == 0 {
		return "", fmt.Errorf("collection id is not configured")
	}

	primaryKey := strings.ToLower(strings.TrimSpace(targetNames[0]))
	if cached, ok := resolvedCollectionCache.Load(primaryKey); ok {
		if id, okStr := cached.(string); okStr && id != "" {
			return id, nil
		}
	}

	endpoint := strings.TrimRight(cfg.Endpoint, "/")
	candidates := []string{
		fmt.Sprintf("%s/databases/%s/collections", endpoint, cfg.DatabaseID),
		fmt.Sprintf("%s/tablesdb/%s/tables", endpoint, cfg.DatabaseID),
	}

	client := &http.Client{Timeout: 8 * time.Second}
	var diagnostics []string

	for _, rawURL := range candidates {
		req, err := http.NewRequest("GET", rawURL, nil)
		if err != nil {
			diagnostics = append(diagnostics, err.Error())
			continue
		}
		req.Header.Set("X-Appwrite-Project", cfg.ProjectID)
		req.Header.Set("X-Appwrite-Key", cfg.APIKey)

		resp, err := client.Do(req)
		if err != nil {
			diagnostics = append(diagnostics, err.Error())
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 400 {
			diagnostics = append(diagnostics, fmt.Sprintf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body))))
			continue
		}

		var parsed struct {
			Collections []struct {
				ID   string `json:"$id"`
				Name string `json:"name"`
			} `json:"collections"`
			Tables []struct {
				ID   string `json:"$id"`
				Name string `json:"name"`
			} `json:"tables"`
		}
		if err := json.Unmarshal(body, &parsed); err != nil {
			diagnostics = append(diagnostics, err.Error())
			continue
		}

		all := append(parsed.Collections, parsed.Tables...)
		for _, item := range all {
			for _, name := range targetNames {
				if strings.EqualFold(strings.TrimSpace(item.Name), strings.TrimSpace(name)) ||
					strings.EqualFold(strings.TrimSpace(item.ID), strings.TrimSpace(name)) {
					resolvedCollectionCache.Store(primaryKey, item.ID)
					return item.ID, nil
				}
			}
		}
		diagnostics = append(diagnostics, fmt.Sprintf("listed %d tables/collections without match", len(all)))
	}

	envKey := "APPWRITE_COLLECTION_" + strings.ToUpper(targetNames[0])
	if len(diagnostics) > 0 {
		return "", fmt.Errorf("Set %s in Appwrite Function Environment Variables (auto-lookup failed: %s)", envKey, strings.Join(diagnostics, " | "))
	}
	return "", fmt.Errorf("Set %s in Appwrite Function Environment Variables", envKey)
}
