package handlers

import (
	"testing"
)

func TestHandleWithContextSecurityGuards(t *testing.T) {
	r := &Router{}

	// 1. Empty body with HTTP trigger must be rejected (cron-only).
	emptyHttpRes := r.HandleWithContext("", RequestContext{Trigger: "http"})
	if emptyHttpRes.Success || emptyHttpRes.Error == nil || emptyHttpRes.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED for HTTP empty-body execution, got %+v", emptyHttpRes)
	}

	// 2. Non-ping action without VerifiedUserID must be rejected even if JSON specifies userId/userEmail.
	unauthActionRes := r.HandleWithContext(
		`{"action":"notes.list","userId":"spoofed_id","userEmail":"spoof@example.com"}`,
		RequestContext{Trigger: "http", VerifiedUserID: ""},
	)
	if unauthActionRes.Success || unauthActionRes.Error == nil || unauthActionRes.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED when VerifiedUserID is empty, got %+v", unauthActionRes)
	}

	// 3. Ping succeeds without touching DB.
	pingRes := r.HandleWithContext(`{"action":"ping"}`, RequestContext{Trigger: "http"})
	if !pingRes.Success || pingRes.Data != "pong" {
		t.Fatalf("expected ping pong response, got %+v", pingRes)
	}
}
