package rbac

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

type RequireRole struct {
	Roles []string
}

func Role(roles ...string) RequireRole {
	return RequireRole{Roles: roles}
}

func (m RequireRole) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	allowed, err := HasRole(r, user, m.Roles...)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

type RequirePermission struct {
	Permissions []string
}

func Permission(permissions ...string) RequirePermission {
	return RequirePermission{Permissions: permissions}
}

func (m RequirePermission) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	allowed, err := HasAnyPermission(r, user, m.Permissions...)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
