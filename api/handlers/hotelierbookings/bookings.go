package hotelierbookings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	bookings, purchases, err := services.From(r).Ops.HotelierBookingsIndex(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"bookings": bookings, "purchase_requests": purchases})
	}
	return inertia.Render("Hotelier/Bookings/Index", inertia.Props{
		"bookings":         bookings,
		"purchaseRequests": purchases,
	})
}
