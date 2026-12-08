package config

import (
	"os"
	"strings"
)

type Config struct {
	Endpoint         string
	ProjectID        string
	APIKey           string
	DatabaseID       string
	StorageBucketID  string
	FCMProviderID    string
	ColCategories    string
	ColTasks         string
	ColReminders     string
	ColProjects      string
	ColProjectLogs   string
	ColRecords       string
	ColRecordEntries string
	ColPlans         string
	ColNotes         string
	ColIdeas         string
	ColActivityLogs  string
}

func LoadConfig() *Config {
	cfg := &Config{
		Endpoint:         os.Getenv("APPWRITE_ENDPOINT"),
		ProjectID:        os.Getenv("APPWRITE_PROJECT_ID"),
		APIKey:           os.Getenv("APPWRITE_API_KEY"),
		DatabaseID:       os.Getenv("APPWRITE_DATABASE_ID"),
		StorageBucketID:  os.Getenv("APPWRITE_STORAGE_BUCKET_ID"),
		FCMProviderID:    os.Getenv("APPWRITE_FCM_PROVIDER_ID"),
		ColCategories:    os.Getenv("APPWRITE_COLLECTION_CATEGORIES"),
		ColTasks:         os.Getenv("APPWRITE_COLLECTION_TASKS"),
		ColReminders:     os.Getenv("APPWRITE_COLLECTION_REMINDERS"),
		ColProjects:      os.Getenv("APPWRITE_COLLECTION_PROJECTS"),
		ColProjectLogs:   os.Getenv("APPWRITE_COLLECTION_PROJECT_LOGS"),
		ColRecords:       os.Getenv("APPWRITE_COLLECTION_RECORDS"),
		ColRecordEntries: os.Getenv("APPWRITE_COLLECTION_RECORD_ENTRIES"),
		ColPlans:         os.Getenv("APPWRITE_COLLECTION_PLANS"),
		ColNotes:         os.Getenv("APPWRITE_COLLECTION_NOTES"),
		ColIdeas:         os.Getenv("APPWRITE_COLLECTION_IDEAS"),
		ColActivityLogs:  os.Getenv("APPWRITE_COLLECTION_ACTIVITY_LOGS"),
	}

	if cfg.ColPlans == "" {
		cfg.ColPlans = "plans"
	}

	if cfg.StorageBucketID == "" {
		cfg.StorageBucketID = "6b103be8001a6eb4405a"
	}

	if cfg.FCMProviderID == "" {
		cfg.FCMProviderID = "6b1768f80023ba17ff1e"
	}

	// Fallback to Appwrite's automatically injected variables if custom ones aren't set
	if cfg.ProjectID == "" {
		cfg.ProjectID = os.Getenv("APPWRITE_FUNCTION_PROJECT_ID")
	}
	if cfg.Endpoint == "" {
		cfg.Endpoint = os.Getenv("APPWRITE_FUNCTION_API_ENDPOINT")
		if cfg.Endpoint == "" {
			cfg.Endpoint = "https://cloud.appwrite.io/v1" // Default for cloud
		}
	}

	var missing []string
	if cfg.Endpoint == "" { missing = append(missing, "Endpoint") }
	if cfg.ProjectID == "" { missing = append(missing, "ProjectID") }
	if cfg.APIKey == "" { missing = append(missing, "APPWRITE_API_KEY") }
	if cfg.DatabaseID == "" { missing = append(missing, "APPWRITE_DATABASE_ID") }

	if len(missing) > 0 {
		panic("CRITICAL CONFIGURATION ERROR: Missing required Appwrite environment variables: " + strings.Join(missing, ", "))
	}

	return cfg
}
