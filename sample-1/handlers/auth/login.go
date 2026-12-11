package authhandler

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

type LoginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Login(r *web.Request) *web.Response {
	// 1. Read email and password from the request.
	form, err := r.Bind[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	// 2. Authenticate the user and create a session.
	if err := auth.Attempt(r, form.Email, form.Password, false); err != nil {
		return web.Fail(err)
	}

	// 3. Get the authenticated user.
	user := models.CurrentUser(r)

	if user == nil || user.RoleID == nil {
		_ = auth.Logout(r)
		return web.Abort(http.StatusForbidden)
	}

	// 4. Fetch the user's actual role from PostgreSQL.
	role, err := db.SelectOne[string](
		r,
		"SELECT name FROM roles WHERE id = ?",
		*user.RoleID,
	)
	if err != nil {
		_ = auth.Logout(r)
		return web.Fail(err)
	}

	// 5. Redirect according to the database role.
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
