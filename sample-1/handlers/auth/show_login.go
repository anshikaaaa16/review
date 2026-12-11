package authhandler

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
)

func ShowLogin(r *web.Request) *web.Response {
	if user := models.CurrentUser(r); user != nil {
		role, err := rbac.UserRole(r, user)
		if err != nil {
			return web.Fail(err)
		}

		switch role {
		case models.RoleAdmin:
			return web.Redirect("/admin/dashboard")
		case models.RoleHotelier:
			return web.Redirect("/hotelier/dashboard")
		}
	}

	return inertia.Render("Auth/Login")
}
