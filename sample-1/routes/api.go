package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/adminbranding"
	agentapi "app/handlers/api/agent"
	"app/handlers/apitokens"
	"app/models"
	"app/rbac"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	v1 := route.Prefix("/v1")
	v1.Get("/branding", adminbranding.PublicAPI)
	v1.Post("/auth/login", agentapi.Login)

	agentAuth := v1.Middleware(auth.Via(apitokens.User), rbac.Role(models.RoleAgent))
	agentAuth.Post("/auth/logout", agentapi.Logout)
	agentAuth.Get("/auth/me", agentapi.Me)
	agentAuth.Put("/auth/profile", agentapi.UpdateProfile)
	agentAuth.Put("/auth/password", agentapi.UpdatePassword)

	agentAuth.Middleware(rbac.Permission(models.PermissionCatalogSearch)).Group(func(r *routing.Router) {
		r.Get("/taxonomies", agentapi.Taxonomies)
		r.Get("/hotels", agentapi.SearchHotels)
		r.Get("/hotels/{hotel}", agentapi.ShowHotel)
		r.Get("/hotels/{hotel}/availability-calendar", agentapi.AvailabilityCalendar)
	})

	agentAuth.Middleware(rbac.Permission(models.PermissionBookingView)).Group(func(r *routing.Router) {
		r.Get("/bookings", agentapi.ListBookings)
		r.Get("/bookings/{booking}", agentapi.ShowBooking)
	})
	agentAuth.Middleware(rbac.Permission(models.PermissionBookingCreate)).Post("/bookings", agentapi.CreateBooking)
	agentAuth.Middleware(rbac.Permission(models.PermissionBookingCancel)).Post("/bookings/{booking}/cancel", agentapi.CancelBooking)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"laravel": laravel.Version,
		"api":     "v1",
		"service": "TripFactory B2B Hotel Marketplace API",
	})
}
