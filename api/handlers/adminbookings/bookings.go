package adminbookings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	bookings, roomMarkups, confirmLogs, err := services.From(r).Ops.AdminBookingsIndex(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"bookings": bookings, "room_markups": roomMarkups, "confirmations": confirmLogs})
	}
	return inertia.Render("Admin/Bookings/Index", inertia.Props{
		"bookings":      bookings,
		"roomMarkups":   roomMarkups,
		"confirmations": confirmLogs,
	})
}
