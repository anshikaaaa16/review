package authhandler

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
)

type LoginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Login(r *web.Request) *web.Response {
	form, err := r.Bind[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Email, form.Password, false); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user == nil || user.RoleID == nil {
		_ = auth.Logout(r)
		return web.Abort(http.StatusForbidden)
	}
	portal, err := rbac.PortalAccess(r, user)
	if err != nil {
		_ = auth.Logout(r)
		return web.Fail(err)
	}
	switch portal {
	case "admin":
		return web.Redirect("/admin/dashboard")
	case "hotelier":
		return web.Redirect("/hotelier/dashboard")
	default:
		_ = auth.Logout(r)
		return web.Abort(http.StatusForbidden)
	}
}
