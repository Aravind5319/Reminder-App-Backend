package config

import (
	"os"
)

type Config struct {
	Endpoint         string
	ProjectID        string
	APIKey           string
	DatabaseID       string
	ColCategories    string
	ColTasks         string
	ColReminders     string
	ColProjects      string
	ColProjectLogs   string
	ColRecords       string
	ColRecordEntries string
	ColPlans         string
	ColActivityLogs  string
}

func LoadConfig() *Config {
	cfg := &Config{
		Endpoint:         os.Getenv("APPWRITE_ENDPOINT"),
		ProjectID:        os.Getenv("APPWRITE_PROJECT_ID"),
		APIKey:           os.Getenv("APPWRITE_API_KEY"),
		DatabaseID:       os.Getenv("APPWRITE_DATABASE_ID"),
		ColCategories:    os.Getenv("APPWRITE_COLLECTION_CATEGORIES"),
		ColTasks:         os.Getenv("APPWRITE_COLLECTION_TASKS"),
		ColReminders:     os.Getenv("APPWRITE_COLLECTION_REMINDERS"),
		ColProjects:      os.Getenv("APPWRITE_COLLECTION_PROJECTS"),
		ColProjectLogs:   os.Getenv("APPWRITE_COLLECTION_PROJECT_LOGS"),
		ColRecords:       os.Getenv("APPWRITE_COLLECTION_RECORDS"),
		ColRecordEntries: os.Getenv("APPWRITE_COLLECTION_RECORD_ENTRIES"),
		ColPlans:         os.Getenv("APPWRITE_COLLECTION_PLANS"),
		ColActivityLogs:  os.Getenv("APPWRITE_COLLECTION_ACTIVITY_LOGS"),
	}

	if cfg.Endpoint == "" || cfg.ProjectID == "" || cfg.APIKey == "" || cfg.DatabaseID == "" {
		panic("CRITICAL CONFIGURATION ERROR: Missing required Appwrite environment variables (APPWRITE_ENDPOINT, APPWRITE_PROJECT_ID, APPWRITE_API_KEY, APPWRITE_DATABASE_ID)")
	}

	return cfg
}
