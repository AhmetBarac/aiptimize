package api

import (
	"net/http"
	"testing"
)

// The login response must carry the role: the navigation reads it right away, so
// an empty role hides Settings until a full reload.
func TestLoginReturnsRole(t *testing.T) {
	a := newTestAPI(t, nil)
	a.setup()
	a.post("/api/v1/auth/logout", map[string]any{})

	resp, body := a.post("/api/v1/auth/login", map[string]any{
		"username": "admin", "password": "very-secret-1",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login: %d %s", resp.StatusCode, body)
	}
	user := decodeMap(t, body)["user"].(map[string]any)
	if user["role"] != "admin" {
		t.Fatalf("role = %v, want admin", user["role"])
	}
}

// A username typed with autocapitalise on a phone should still find the account.
func TestLoginAcceptsUsernameCaseInsensitive(t *testing.T) {
	a := newTestAPI(t, nil)
	a.setup()
	a.post("/api/v1/auth/logout", map[string]any{})

	resp, body := a.post("/api/v1/auth/login", map[string]any{
		"username": "Admin", "password": "very-secret-1",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login with capitalised username: %d %s", resp.StatusCode, body)
	}
}
