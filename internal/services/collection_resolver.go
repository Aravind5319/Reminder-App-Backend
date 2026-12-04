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

	for _, rawURL := range candidates {
		req, err := http.NewRequest("GET", rawURL, nil)
		if err != nil {
			continue
		}
		req.Header.Set("X-Appwrite-Project", cfg.ProjectID)
		req.Header.Set("X-Appwrite-Key", cfg.APIKey)

		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 400 {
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
	}

	return "", fmt.Errorf("Appwrite collection %q not found — set APPWRITE_COLLECTION_%s in Function env vars", targetNames[0], strings.ToUpper(targetNames[0]))
}
