package hotelierhandler

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
	"app/services"
)

func Dashboard(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		role, err := rbac.UserRole(r, user)
		if err != nil {
			return web.Fail(err)
		}
		permissions, err := rbac.UserPermissions(r, user)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"message": "Hotelier dashboard", "user": user, "role": role, "permissions": permissions})
	}
	props, err := services.From(r).Dashboards.HotelierDashboard(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Hotelier/Dashboard", inertia.Props(props))
}
