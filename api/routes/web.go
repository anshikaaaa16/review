package routes

import (
	"net/http"

	adminhandler "app/handlers/admin"
	"app/handlers/adminagents"
	"app/handlers/adminbookings"
	"app/handlers/adminbranding"
	"app/handlers/adminhotels"
	"app/handlers/adminpurchases"
	"app/handlers/auditlogs"
	authhandler "app/handlers/auth"
	hotelierhandler "app/handlers/hotelier"
	"app/handlers/hotelierbookings"
	"app/handlers/hotelierprofile"
	"app/handlers/hoteliers"
	"app/handlers/hotelmedia"
	"app/handlers/hotels"
	"app/handlers/masterdata"
	"app/handlers/roles"
	"app/handlers/roominventories"
	"app/handlers/roomtypes"
	"app/handlers/users"
	"app/handlers/welcome"
	"app/rbac"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/login", authhandler.ShowLogin).Name("login")
	route.Post("/login", authhandler.Login)
	route.Post("/logout", authhandler.Logout)

	authenticated := route.Middleware(auth.Authenticate{})
	authenticated.Get("/me", authhandler.Me).Name("auth.me")

	// Shared Account & Password Settings for all authenticated web portal users
	authenticated.Get("/account", hotelierprofile.Show).Name("account.show")
	authenticated.Match([]string{http.MethodPut, http.MethodPatch}, "/account", hotelierprofile.Update).Name("account.update")
	authenticated.Match([]string{http.MethodPut, http.MethodPatch}, "/account/password", hotelierprofile.UpdatePassword).Name("account.password")

	// Admin Portal - gated by DB-driven roles.portal_access = 'admin' (cache-first)
	admin := authenticated.Prefix("/admin").Name("admin.").Middleware(rbac.Portal("admin"))
	admin.Get("/dashboard", adminhandler.Dashboard).Name("dashboard")

	admin.Middleware(rbac.Permission("hotelier.view")).Resource("hoteliers", routing.Resource{
		Index: hoteliers.Index,
		Show:  hoteliers.Show,
	})
	admin.Middleware(rbac.Permission("hotelier.create")).Resource("hoteliers", routing.Resource{
		Store: hoteliers.Store,
	})
	admin.Middleware(rbac.Permission("hotelier.update")).Resource("hoteliers", routing.Resource{
		Update: hoteliers.Update,
	})
	admin.Middleware(rbac.Permission("hotelier.delete")).Resource("hoteliers", routing.Resource{
		Destroy: hoteliers.Destroy,
	})

    // Master taxonomy CRUD (gated by hotel.view)
	admin.Middleware(rbac.Permission("hotel.view")).Get("/master-data", masterdata.Index).Name("masterdata.index")
	admin.Middleware(rbac.Permission("hotel.view")).Post("/master-data/{kind}", masterdata.Store).Name("masterdata.store")
	admin.Middleware(rbac.Permission("hotel.view")).Match([]string{http.MethodPut, http.MethodPatch}, "/master-data/{kind}/{id}", masterdata.Update).Name("masterdata.update")
	admin.Middleware(rbac.Permission("hotel.view")).Delete("/master-data/{kind}/{id}", masterdata.Destroy).Name("masterdata.destroy")

	// Hotel curation (is_featured, badges) and internal supplier details
	admin.Middleware(rbac.Permission("hotel.view")).Match([]string{http.MethodPut, http.MethodPatch}, "/hotels/{hotel}/curation", adminhotels.UpdateCuration).Name("hotels.curation")
	admin.Middleware(rbac.Permission("hotel.view")).Get("/hotels/{hotel}/supplier", adminhotels.ShowSupplier).Name("hotels.supplier.show")
	admin.Middleware(rbac.Permission("hotel.view")).Match([]string{http.MethodPut, http.MethodPatch}, "/hotels/{hotel}/supplier", adminhotels.UpdateCuration).Name("hotels.supplier.update")

	// Travel Agents CRUD
	admin.Middleware(rbac.Permission("agent.view")).Get("/agents", adminagents.Index).Name("agents.index")
	admin.Middleware(rbac.Permission("agent.create")).Post("/agents", adminagents.Store).Name("agents.store")
	admin.Middleware(rbac.Permission("agent.update")).Match([]string{http.MethodPut, http.MethodPatch}, "/agents/{agent}", adminagents.Update).Name("agents.update")
	admin.Middleware(rbac.Permission("agent.delete")).Delete("/agents/{agent}", adminagents.Destroy).Name("agents.destroy")

	// B2B Bookings & Markup management
	admin.Middleware(rbac.Permission("booking.view")).Get("/bookings", adminbookings.Index).Name("bookings.index")
	admin.Middleware(rbac.Permission("booking.approve")).Post("/bookings/{booking}/approve", adminbookings.Approve).Name("bookings.approve")
	admin.Middleware(rbac.Permission("booking.cancel")).Post("/bookings/{booking}/cancel", adminbookings.Cancel).Name("bookings.cancel")
	admin.Match([]string{http.MethodPut, http.MethodPatch}, "/room-types/{room_type}/markup", adminbookings.UpdateMarkup).Name("room-types.markup")

	// Allotment Purchases (gated by hotel.view)
	admin.Middleware(rbac.Permission("hotel.view")).Get("/purchases", adminpurchases.Index).Name("purchases.index")
	admin.Middleware(rbac.Permission("hotel.view")).Post("/purchases", adminpurchases.Store).Name("purchases.store")
	admin.Middleware(rbac.Permission("hotel.view")).Post("/purchases/{purchase}/cancel", adminpurchases.Cancel).Name("purchases.cancel")

	// Audit Trail
	admin.Middleware(rbac.Permission("audit.view")).Get("/audit-logs", auditlogs.Index).Name("auditlogs.index")

	// Platform Branding Settings
	branding := admin.Middleware(rbac.Permission("branding.manage"))
	branding.Get("/branding", adminbranding.Show).Name("branding.show")
	branding.Match([]string{http.MethodPut, http.MethodPatch}, "/branding", adminbranding.Update).Name("branding.update")
	branding.Post("/branding/logo", adminbranding.UploadLogo).Name("branding.logo.upload")
	branding.Delete("/branding/logo", adminbranding.RemoveLogo).Name("branding.logo.remove")
	branding.Post("/branding/reset", adminbranding.Reset).Name("branding.reset")

	// Users & Per-User RBAC Management - permission-middleware-first (no hardcoded role check)
	admin.Middleware(rbac.Permission("admin.view")).Get("/users", users.Index).Name("users.index")
	admin.Middleware(rbac.Permission("admin.view")).Get("/users/{user}", users.Show).Name("users.show")
	admin.Middleware(rbac.Permission("admin.create")).Post("/users", users.Store).Name("users.store")
	admin.Middleware(rbac.Permission("admin.update")).Match([]string{http.MethodPut, http.MethodPatch}, "/users/{user}", users.Update).Name("users.update")
	admin.Middleware(rbac.Permission("admin.delete")).Delete("/users/{user}", users.Destroy).Name("users.destroy")

	// Backwards-compatible route aliases for /admin/admins
	admin.Middleware(rbac.Permission("admin.view")).Get("/admins", users.Index).Name("admins.index")
	admin.Middleware(rbac.Permission("admin.view")).Get("/admins/{admin}", users.Show).Name("admins.show")
	admin.Middleware(rbac.Permission("admin.create")).Post("/admins", users.Store).Name("admins.store")
	admin.Middleware(rbac.Permission("admin.update")).Match([]string{http.MethodPut, http.MethodPatch}, "/admins/{admin}", users.Update).Name("admins.update")
	admin.Middleware(rbac.Permission("admin.delete")).Delete("/admins/{admin}", users.Destroy).Name("admins.destroy")

	// Dynamic RBAC Roles & Permissions Management
	admin.Middleware(rbac.Permission("role.view")).Get("/roles", roles.Index).Name("roles.index")
	admin.Middleware(rbac.Permission("role.manage")).Post("/roles", roles.Store).Name("roles.store")
	admin.Middleware(rbac.Permission("role.manage")).Match([]string{http.MethodPut, http.MethodPatch}, "/roles/{role}", roles.Update).Name("roles.update")
	admin.Middleware(rbac.Permission("role.manage")).Delete("/roles/{role}", roles.Destroy).Name("roles.destroy")
	admin.Middleware(rbac.Permission("role.manage")).Post("/permissions", roles.StorePermission).Name("permissions.store")
	admin.Middleware(rbac.Permission("role.manage")).Match([]string{http.MethodPut, http.MethodPatch}, "/permissions/{permission}", roles.UpdatePermission).Name("permissions.update")
	admin.Middleware(rbac.Permission("role.manage")).Delete("/permissions/{permission}", roles.DestroyPermission).Name("permissions.destroy")

	// Hotelier Portal - gated by DB-driven roles.portal_access = 'hotelier' (cache-first)
	hotelier := authenticated.Prefix("/hotelier").Name("hotelier.").Middleware(rbac.Portal("hotelier"))
	hotelier.Get("/dashboard", hotelierhandler.Dashboard).Name("dashboard")
	hotelier.Get("/bookings", hotelierbookings.Index).Name("bookings.index")
	hotelier.Post("/bookings/{booking}/approve", hotelierbookings.Approve).Name("bookings.approve")
	hotelier.Post("/bookings/{booking}/reject", hotelierbookings.Reject).Name("bookings.reject")
	hotelier.Post("/bookings/{booking}/confirm-hcn", hotelierbookings.SaveHCN).Name("bookings.hcn")
	hotelier.Post("/purchases/{purchase}/approve", hotelierbookings.ApprovePurchase).Name("purchases.approve")
	hotelier.Post("/purchases/{purchase}/reject", hotelierbookings.RejectPurchase).Name("purchases.reject")
	hotelier.Singleton("profile", routing.Singleton{
		Show:   hotelierprofile.Show,
		Update: hotelierprofile.Update,
	})
	hotelier.Match([]string{http.MethodPut, http.MethodPatch}, "/profile/password", hotelierprofile.UpdatePassword).Name("profile.password")

	// Hotels CRUD
	authenticated.Middleware(rbac.Permission("hotel.view")).Resource("hotels", routing.Resource{
		Index: hotels.Index,
		Show:  hotels.Show,
	})
	authenticated.Middleware(rbac.Permission("hotel.create")).Resource("hotels", routing.Resource{
		Store: hotels.Store,
	})
	authenticated.Middleware(rbac.Permission("hotel.update")).Resource("hotels", routing.Resource{
		Update: hotels.Update,
	})
	authenticated.Middleware(rbac.Permission("hotel.delete")).Resource("hotels", routing.Resource{
		Destroy: hotels.Destroy,
	})

	// Hotel media uploads & gallery ordering
	hotelMedia := authenticated.Prefix("/hotels/{hotel}/media").Name("hotels.media.").Middleware(rbac.Permission("hotel.update"))
	hotelMedia.Post("/featured", hotelmedia.UploadFeatured).Name("featured")
	hotelMedia.Delete("/featured", hotelmedia.DestroyFeatured).Name("featured.destroy")
	hotelMedia.Post("/gallery", hotelmedia.StoreGallery).Name("gallery.store")
	hotelMedia.Put("/gallery/order", hotelmedia.ReorderGallery).Name("gallery.reorder")
	hotelMedia.Delete("/gallery/{image}", hotelmedia.DestroyGallery).Name("gallery.destroy")

	// Room types under a hotel
	hotelRoomTypes := authenticated.Prefix("/hotels/{hotel}").Name("hotels.")
	hotelRoomTypes.Middleware(rbac.Permission("hotel.view")).Resource("room-types", routing.Resource{
		Index: roomtypes.Index,
		Show:  roomtypes.Show,
	})
	hotelRoomTypes.Middleware(rbac.Permission("hotel.update")).Resource("room-types", routing.Resource{
		Store:   roomtypes.Store,
		Update:  roomtypes.Update,
		Destroy: roomtypes.Destroy,
	})
	hotelRoomTypes.Middleware(rbac.Permission("hotel.update")).Match(
		[]string{http.MethodPut, http.MethodPatch},
		"/room-types/{room_type}/booking-mode",
		roomtypes.UpdateBookingMode,
	).Name("room-types.booking-mode")

	// Daily room inventory, pricing & platform allotment
	roomInventory := authenticated.Prefix("/hotels/{hotel}/room-types/{room_type}").Name("hotels.room-types.")
	roomInventory.Middleware(rbac.Permission("hotel.view")).Get("/inventory", roominventories.Index).Name("inventory.index")
	roomInventory.Middleware(rbac.Permission("hotel.update")).Put("/inventory", roominventories.Upsert).Name("inventory.upsert")
	roomInventory.Middleware(rbac.Permission("hotel.update")).Delete("/inventory/{inventory}", roominventories.Destroy).Name("inventory.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
