package apitokens

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// User is a stateless request guard for auth.Via(apitokens.User).
func User(r *web.Request) (*models.User, error) {
	user, err := services.From(r).Auth.ResolveBearerUser(r, r.BearerToken())
	if err != nil || user == nil {
		return nil, err
	}
	return auth.Found(user, nil)
}

