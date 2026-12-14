package authhandler

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/login")
}
