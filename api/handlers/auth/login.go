package authhandler

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/services"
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
	role, err := services.From(r).Auth.ResolveRoleName(r, *user.RoleID)
	if err != nil {
		_ = auth.Logout(r)
		return web.Fail(err)
	}
	switch role {
	case models.RoleSuperAdmin, models.RoleAdmin:
		return web.Redirect("/admin/dashboard")
	case models.RoleHotelier:
		return web.Redirect("/hotelier/dashboard")
	default:
		_ = auth.Logout(r)
		return web.Abort(http.StatusForbidden)
	}
}

