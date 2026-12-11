package apitokens

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const defaultTokenTTL = 30 * 24 * time.Hour

func Hash(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

// Issue generates a new random Bearer token, stores its SHA-256 hash in api_tokens,
// and returns the plaintext token once to the caller.
func Issue(ctx context.Context, userID int64, name string) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generating token bytes: %w", err)
	}
	plain := hex.EncodeToString(buf)
	if name == "" {
		name = "B2B Agent Portal"
	}
	expiresAt := time.Now().UTC().Add(defaultTokenTTL)

	_, err := db.Exec(ctx, `
		INSERT INTO api_tokens (user_id, name, token_hash, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`, userID, name, Hash(plain), expiresAt)
	if err != nil {
		return "", fmt.Errorf("storing api token: %w", err)
	}

	return plain, nil
}

// Revoke deletes the token matching the given plaintext bearer token.
func Revoke(ctx context.Context, plain string) error {
	if plain == "" {
		return nil
	}
	_, err := db.Exec(ctx, "DELETE FROM api_tokens WHERE token_hash = ?", Hash(plain))
	return err
}

// User is a stateless request guard for auth.Via(apitokens.User).
func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	token, err := model.Query[models.APIToken]().
		WhereEq("token_hash", Hash(plain)).
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if token.ExpiresAt != nil && token.ExpiresAt.Before(time.Now().UTC()) {
		_, _ = db.Exec(r, "DELETE FROM api_tokens WHERE id = ?", token.ID)
		return nil, nil
	}

	user, err := model.Query[models.User]().Find(r, token.UserID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	_, _ = db.Exec(r, "UPDATE api_tokens SET last_used_at = CURRENT_TIMESTAMP WHERE id = ?", token.ID)

	return auth.Found(&user, nil)
}
