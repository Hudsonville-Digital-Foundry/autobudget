package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"autobudget/models"
)

const (
	// accessTTL is how long an OAuth access token lasts. Clients refresh it without asking the
	// user again.
	accessTTL  = time.Hour
	refreshTTL = 30 * 24 * time.Hour
)

func hash(secret string) string {
	sum := sha256.Sum256([]byte(secret))

	return hex.EncodeToString(sum[:])
}

func secret(prefix string) string {
	return prefix + "_" + str.Random(48)
}

func usable(ctx context.Context, token AccessToken) bool {
	return token.RevokedAt == nil && (token.ExpiresAt == nil || token.ExpiresAt.After(date.Now(ctx)))
}

// Personal issues a long-lived token someone pastes into an MCP client that takes a header,
// such as Claude Code. It returns the token and its secret, which is shown once.
func Personal(ctx context.Context, user *models.User, name string) (AccessToken, string, error) {
	accessToken := secret("abp")
	token := AccessToken{UserID: user.ID, Name: name, TokenHash: hash(accessToken)}

	return token, accessToken, model.Create(ctx, &token)
}

type issued struct {
	token        AccessToken
	accessToken  string
	refreshToken string
}

// forClient issues a short-lived access token with a refresh token, for a client that connected
// through OAuth.
func forClient(ctx context.Context, userID int64, clientID, clientName string) (issued, error) {
	accessToken, refreshToken := secret("aba"), secret("abr")
	now := date.Now(ctx)
	refreshHash := hash(refreshToken)
	expiresAt, refreshExpiresAt := now.Add(accessTTL), now.Add(refreshTTL)

	token := AccessToken{
		UserID:           userID,
		Name:             clientName,
		ClientID:         &clientID,
		TokenHash:        hash(accessToken),
		RefreshHash:      &refreshHash,
		ExpiresAt:        &expiresAt,
		RefreshExpiresAt: &refreshExpiresAt,
	}

	return issued{token: token, accessToken: accessToken, refreshToken: refreshToken}, model.Create(ctx, &token)
}

// Authenticate returns the person a bearer token belongs to, if it is live, or nil.
func Authenticate(ctx context.Context, bearer string) (*models.User, error) {
	token, err := model.Query[AccessToken]().WhereEq("token_hash", hash(bearer)).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if !usable(ctx, token) {
		return nil, nil
	}

	user, err := model.Find[models.User](ctx, token.UserID)
	if db.IsNotFound(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &user, model.Update(ctx, &token, db.Values{"last_used_at": date.Now(ctx)})
}

func revoke(ctx context.Context, token *AccessToken) error {
	return model.Update(ctx, token, db.Values{"revoked_at": date.Now(ctx)})
}
