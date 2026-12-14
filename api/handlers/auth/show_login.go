package authhandler

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
)

func ShowLogin(r *web.Request) *web.Response {
	if user := models.CurrentUser(r); user != nil {
		portal, err := rbac.PortalAccess(r, user)
		if err != nil {
			return web.Fail(err)
		}
		switch portal {
		case "admin":
			return web.Redirect("/admin/dashboard")
		case "hotelier":
			return web.Redirect("/hotelier/dashboard")
		}
	}

	return inertia.Render("Auth/Login")
}
