package services

import (
	"testing"

	"github.com/appwrite/sdk-for-go/users"
)

func TestExtractDocumentOwner(t *testing.T) {
	uid, legacy := ExtractDocumentOwner([]string{
		`read("user:user_abc123")`,
		`update("user:user_abc123")`,
		`delete("user:user_abc123")`,
	})
	if uid != "user_abc123" || legacy != "" {
		t.Fatalf("expected (user_abc123, \"\"), got (%q, %q)", uid, legacy)
	}

	uidLegacy, legacyEmail := ExtractDocumentOwner([]string{`read("any")`})
	if uidLegacy != "" || legacyEmail != PrimaryLegacyOwnerEmail {
		t.Fatalf("expected legacy owner fallback (%q), got (%q, %q)", PrimaryLegacyOwnerEmail, uidLegacy, legacyEmail)
	}
}

func TestCollectPushTargetIDsWithoutOwnerDoesNotBroadcast(t *testing.T) {
	svc := &PushService{Users: &users.Users{}}
	ids, err := svc.CollectPushTargetIDs("", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ids) != 0 {
		t.Fatalf("expected no targets when owner is unspecified, got %v", ids)
	}
}

func TestDocBelongsToUserRejectsEmptyIdentity(t *testing.T) {
	perms := []string{`read("user:user_abc123")`}

	if DocBelongsToUser(perms, UserScope{UserID: "", UserEmail: ""}) {
		t.Fatalf("expected empty UserScope without IsSystemCron to be denied")
	}
	if DocBelongsToUser([]string{`read("any")`}, UserScope{UserID: "", UserEmail: PrimaryLegacyOwnerEmail}) {
		t.Fatalf("expected empty UserID to be denied even if email matches legacy owner")
	}
	if !DocBelongsToUser(perms, UserScope{IsSystemCron: true}) {
		t.Fatalf("expected IsSystemCron scope to be allowed")
	}
	if !DocBelongsToUser(perms, UserScope{UserID: "user_abc123"}) {
		t.Fatalf("expected matching user_abc123 to be allowed")
	}
	if DocBelongsToUser(perms, UserScope{UserID: "user_other"}) {
		t.Fatalf("expected different user to be denied")
	}
}
