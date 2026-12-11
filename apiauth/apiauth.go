// Package apiauth authenticates API requests with personal bearer tokens.
package apiauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().WhereEq("api_token", hash(token)).First(r)

	return auth.Found(&user, err)
}

// Issue replaces the user's token and returns the new one, which is shown once and stored only as a hash...
func Issue(ctx context.Context, user *models.User) (string, error) {
	token := rand.Text()

	if err := model.Update(ctx, user, db.Values{"api_token": hash(token)}); err != nil {
		return "", err
	}

	return token, nil
}

func Revoke(ctx context.Context, user *models.User) error {
	return model.Update(ctx, user, db.Values{"api_token": nil})
}

func hash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
