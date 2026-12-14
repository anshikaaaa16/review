package authhandler

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
)

func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	role, err := rbac.UserRole(r, user)
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := rbac.UserPermissions(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"user":        user,
		"role":        role,
		"permissions": permissions,
	})
}
