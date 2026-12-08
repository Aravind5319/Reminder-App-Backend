package appwrite

import (
	"openruntimes/handler/internal/config"

	"time"

	"github.com/appwrite/sdk-for-go/appwrite"
	"github.com/appwrite/sdk-for-go/client"
	"github.com/appwrite/sdk-for-go/databases"
	"github.com/appwrite/sdk-for-go/messaging"
	"github.com/appwrite/sdk-for-go/storage"
	"github.com/appwrite/sdk-for-go/users"
)

func NewClient(cfg *config.Config) client.Client {
	return appwrite.NewClient(
		appwrite.WithEndpoint(cfg.Endpoint),
		appwrite.WithProject(cfg.ProjectID),
		appwrite.WithKey(cfg.APIKey),
		appwrite.WithTimeout(10*time.Second),
	)
}

func NewDatabases(clt client.Client) *databases.Databases {
	return appwrite.NewDatabases(clt)
}

func NewStorage(clt client.Client) *storage.Storage {
	return appwrite.NewStorage(clt)
}

func NewMessaging(clt client.Client) *messaging.Messaging {
	return appwrite.NewMessaging(clt)
}

func NewUsers(clt client.Client) *users.Users {
	return appwrite.NewUsers(clt)
}
