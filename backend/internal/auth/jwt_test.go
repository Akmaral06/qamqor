package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/qamqor/backend/internal/config"
	"github.com/qamqor/backend/internal/models"
)

func testTokenManager() *TokenManager {
	return NewTokenManager(config.JWTConfig{
		AccessSecret:  "test-access-secret",
		RefreshSecret: "test-refresh-secret",
		AccessTTL:     15 * time.Minute,
		RefreshTTL:    7 * 24 * time.Hour,
	})
}

func TestIssueAndParseAccessToken_RoundTrip(t *testing.T) {
	tm := testTokenManager()
	user := models.User{ID: uuid.New(), Role: models.RoleLawyer}

	token, expiresAt, err := tm.IssueAccessToken(user)
	if err != nil {
		t.Fatalf("unexpected error issuing token: %v", err)
	}
	if token == "" {
		t.Fatalf("expected a non-empty token")
	}
	if !expiresAt.After(time.Now()) {
		t.Fatalf("expected expiry to be in the future")
	}

	claims, err := tm.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("unexpected error parsing a freshly-issued token: %v", err)
	}
	if claims.UserID != user.ID {
		t.Errorf("expected UserID %v, got %v", user.ID, claims.UserID)
	}
	if claims.Role != models.RoleLawyer {
		t.Errorf("expected role %q, got %q", models.RoleLawyer, claims.Role)
	}
}

func TestParseAccessToken_RejectsTamperedToken(t *testing.T) {
	tm := testTokenManager()
	user := models.User{ID: uuid.New(), Role: models.RoleClient}

	token, _, err := tm.IssueAccessToken(user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tampered := token[:len(token)-1] + "x"
	if tampered == token {
		t.Skip("could not construct a distinct tampered token for this input")
	}
	if _, err := tm.ParseAccessToken(tampered); err == nil {
		t.Fatalf("expected a tampered token to fail verification")
	}
}

func TestParseAccessToken_RejectsTokenSignedWithDifferentSecret(t *testing.T) {
	tm1 := NewTokenManager(config.JWTConfig{AccessSecret: "secret-one", AccessTTL: time.Hour})
	tm2 := NewTokenManager(config.JWTConfig{AccessSecret: "secret-two", AccessTTL: time.Hour})

	token, _, err := tm1.IssueAccessToken(models.User{ID: uuid.New(), Role: models.RoleAdmin})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := tm2.ParseAccessToken(token); err == nil {
		t.Fatalf("expected a token signed with a different secret to be rejected")
	}
}

func TestParseAccessToken_RejectsExpiredToken(t *testing.T) {
	tm := NewTokenManager(config.JWTConfig{AccessSecret: "test-access-secret", AccessTTL: -1 * time.Minute})
	token, _, err := tm.IssueAccessToken(models.User{ID: uuid.New(), Role: models.RoleClient})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := tm.ParseAccessToken(token); err == nil {
		t.Fatalf("expected an already-expired token to be rejected")
	}
}

func TestIssueRefreshToken_OnlyHashIsDerivedFromPlain(t *testing.T) {
	tm := testTokenManager()

	plain, hash, expiresAt, err := tm.IssueRefreshToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plain == "" || hash == "" {
		t.Fatalf("expected both a plain token and its hash to be non-empty")
	}
	if plain == hash {
		t.Fatalf("the stored hash must not equal the plain token")
	}
	if HashToken(plain) != hash {
		t.Fatalf("expected HashToken(plain) to reproduce the same hash returned by IssueRefreshToken")
	}
	if !expiresAt.After(time.Now()) {
		t.Fatalf("expected refresh token expiry to be in the future")
	}
}

func TestIssueRefreshToken_IsUnpredictable(t *testing.T) {
	tm := testTokenManager()

	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		plain, _, _, err := tm.IssueRefreshToken()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if seen[plain] {
			t.Fatalf("refresh token generator produced a repeat value - RNG may be broken")
		}
		seen[plain] = true
	}
}

func TestHashToken_Deterministic(t *testing.T) {
	if HashToken("abc") != HashToken("abc") {
		t.Fatalf("expected HashToken to be deterministic for the same input")
	}
	if HashToken("abc") == HashToken("abd") {
		t.Fatalf("expected different inputs to produce different hashes")
	}
}
