package services

import (
	"fmt"
	"strings"

	"github.com/appwrite/sdk-for-go/databases"
)

// PrimaryLegacyOwnerEmail owns pre-existing documents created before per-user
// document permissions were enforced. All new documents are tagged with
// explicit user:<userId> permissions, and other users cannot see legacy docs.
const PrimaryLegacyOwnerEmail = "akaravindkamaraju@gmail.com"

type UserScope struct {
	UserID    string
	UserEmail string
}

// OwnerPermissions returns Appwrite document-level permissions restricted to userID.
func OwnerPermissions(userID string) []string {
	uid := strings.TrimSpace(userID)
	if uid == "" {
		return nil
	}
	return []string{
		fmt.Sprintf(`read("user:%s")`, uid),
		fmt.Sprintf(`update("user:%s")`, uid),
		fmt.Sprintf(`delete("user:%s")`, uid),
	}
}

// DocBelongsToUser enforces per-user isolation using Appwrite $permissions.
func DocBelongsToUser(permissions []string, scope UserScope) bool {
	uid := strings.TrimSpace(scope.UserID)
	email := strings.TrimSpace(scope.UserEmail)

	// Internal system/cron execution (no user context)
	if uid == "" && email == "" {
		return true
	}

	hasUserScopedPerm := false
	for _, perm := range permissions {
		if strings.Contains(perm, "user:") {
			hasUserScopedPerm = true
			if uid != "" && strings.Contains(perm, fmt.Sprintf("user:%s", uid)) {
				return true
			}
		}
	}

	if hasUserScopedPerm {
		return false
	}

	// Legacy document without user: permissions -> only visible to primary owner
	return strings.EqualFold(email, PrimaryLegacyOwnerEmail)
}

// CreateDocOptions returns Appwrite CreateDocumentOption(s) that lock a new
// document to the authenticated user when userID is known.
func CreateDocOptions(db *databases.Databases, userID string) []databases.CreateDocumentOption {
	if perms := OwnerPermissions(userID); len(perms) > 0 {
		return []databases.CreateDocumentOption{
			db.WithCreateDocumentPermissions(perms),
		}
	}
	return nil
}
