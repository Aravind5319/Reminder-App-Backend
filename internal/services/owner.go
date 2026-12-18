package services

import (
	"fmt"
	"os"
	"strings"

	"github.com/appwrite/sdk-for-go/databases"
)

// PrimaryLegacyOwnerEmail owns pre-existing documents created before per-user
// document permissions were enforced. All new documents are tagged with
// explicit user:<userId> permissions, and other users cannot see legacy docs.
const PrimaryLegacyOwnerEmail = "akaravindkamaraju@gmail.com"

// LegacyOwnerEmail returns the configured legacy owner email from
// PRIMARY_LEGACY_OWNER_EMAIL env var, falling back to PrimaryLegacyOwnerEmail.
func LegacyOwnerEmail() string {
	if envEmail := strings.TrimSpace(os.Getenv("PRIMARY_LEGACY_OWNER_EMAIL")); envEmail != "" {
		return envEmail
	}
	return PrimaryLegacyOwnerEmail
}

type UserScope struct {
	UserID       string
	UserEmail    string
	IsSystemCron bool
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
	if scope.IsSystemCron {
		return true
	}

	uid := strings.TrimSpace(scope.UserID)
	email := strings.TrimSpace(scope.UserEmail)

	// Deny access when user identity is missing/empty.
	if uid == "" {
		return false
	}

	hasUserScopedPerm := false
	for _, perm := range permissions {
		if strings.Contains(perm, "user:") {
			hasUserScopedPerm = true
			if strings.Contains(perm, fmt.Sprintf("user:%s", uid)) {
				return true
			}
		}
	}

	if hasUserScopedPerm {
		return false
	}

	// Legacy document without user: permissions -> only visible to primary owner
	legacyOwner := LegacyOwnerEmail()
	return legacyOwner != "" && email != "" && strings.EqualFold(email, legacyOwner)
}

// ExtractDocumentOwner resolves the Appwrite userID (or legacy owner email)
// from a document's $permissions list so background notifications only target
// the document's owner.
func ExtractDocumentOwner(permissions []string) (userID string, legacyEmail string) {
	for _, perm := range permissions {
		idx := strings.Index(perm, "user:")
		if idx == -1 {
			continue
		}
		rest := perm[idx+len("user:"):]
		end := strings.IndexAny(rest, `")/ `)
		if end >= 0 {
			rest = rest[:end]
		}
		uid := strings.TrimSpace(rest)
		if uid != "" {
			return uid, ""
		}
	}
	return "", LegacyOwnerEmail()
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
