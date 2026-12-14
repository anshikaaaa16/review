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
	"app/handlers/roominventories"
	"app/handlers/roomtypes"
	"app/handlers/superadmin"
	"app/handlers/welcome"
	"app/models"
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

	// Shared Account & Password Settings for Admin, SuperAdmin, and Hotelier
	authenticated.Get("/account", hotelierprofile.Show).Name("account.show")
	authenticated.Match([]string{http.MethodPut, http.MethodPatch}, "/account", hotelierprofile.Update).Name("account.update")
	authenticated.Match([]string{http.MethodPut, http.MethodPatch}, "/account/password", hotelierprofile.UpdatePassword).Name("account.password")

	admin := authenticated.Prefix("/admin").Name("admin.").Middleware(rbac.Role(models.RoleAdmin))
	admin.Get("/dashboard", adminhandler.Dashboard).Name("dashboard")

	admin.Middleware(rbac.Permission(models.PermissionHotelierView)).Resource("hoteliers", routing.Resource{
		Index: hoteliers.Index,
		Show:  hoteliers.Show,
	})
	admin.Middleware(rbac.Permission(models.PermissionHotelierCreate)).Resource("hoteliers", routing.Resource{
		Store: hoteliers.Store,
	})
	admin.Middleware(rbac.Permission(models.PermissionHotelierUpdate)).Resource("hoteliers", routing.Resource{
		Update: hoteliers.Update,
	})
	admin.Middleware(rbac.Permission(models.PermissionHotelierDelete)).Resource("hoteliers", routing.Resource{
		Destroy: hoteliers.Destroy,
	})

	// Admin-only master taxonomy CRUD (hotel types, traveller types, amenities, badges)
	admin.Get("/master-data", masterdata.Index).Name("masterdata.index")
	admin.Post("/master-data/{kind}", masterdata.Store).Name("masterdata.store")
	admin.Match([]string{http.MethodPut, http.MethodPatch}, "/master-data/{kind}/{id}", masterdata.Update).Name("masterdata.update")
	admin.Delete("/master-data/{kind}/{id}", masterdata.Destroy).Name("masterdata.destroy")

	// Admin-only hotel curation (is_featured, badges) and internal supplier details
	admin.Match([]string{http.MethodPut, http.MethodPatch}, "/hotels/{hotel}/curation", adminhotels.UpdateCuration).Name("hotels.curation")
	admin.Get("/hotels/{hotel}/supplier", adminhotels.ShowSupplier).Name("hotels.supplier.show")
	admin.Match([]string{http.MethodPut, http.MethodPatch}, "/hotels/{hotel}/supplier", adminhotels.UpdateCuration).Name("hotels.supplier.update")

	// Admin-only Travel Agents & B2B Bookings / Pricing Markup management
	admin.Middleware(rbac.Permission(models.PermissionAgentView)).Get("/agents", adminagents.Index).Name("agents.index")
	admin.Middleware(rbac.Permission(models.PermissionAgentCreate)).Post("/agents", adminagents.Store).Name("agents.store")
	admin.Middleware(rbac.Permission(models.PermissionAgentUpdate)).Match([]string{http.MethodPut, http.MethodPatch}, "/agents/{agent}", adminagents.Update).Name("agents.update")
	admin.Middleware(rbac.Permission(models.PermissionAgentDelete)).Delete("/agents/{agent}", adminagents.Destroy).Name("agents.destroy")

	admin.Middleware(rbac.Permission(models.PermissionBookingView)).Get("/bookings", adminbookings.Index).Name("bookings.index")
	admin.Middleware(rbac.Permission(models.PermissionBookingApprove)).Post("/bookings/{booking}/approve", adminbookings.Approve).Name("bookings.approve")
	admin.Middleware(rbac.Permission(models.PermissionBookingCancel)).Post("/bookings/{booking}/cancel", adminbookings.Cancel).Name("bookings.cancel")
	admin.Match([]string{http.MethodPut, http.MethodPatch}, "/room-types/{room_type}/markup", adminbookings.UpdateMarkup).Name("room-types.markup")

	// Admin Allotment Purchases (TripFactory buys fixed room blocks from hotels -> makes them live in Agent Portal)
	admin.Get("/purchases", adminpurchases.Index).Name("purchases.index")
	admin.Post("/purchases", adminpurchases.Store).Name("purchases.store")
	admin.Post("/purchases/{purchase}/cancel", adminpurchases.Cancel).Name("purchases.cancel")

	// Admin & SuperAdmin Audit Trail (DB log of all hotel price/room/profile/admin changes)
	admin.Middleware(rbac.Permission(models.PermissionAuditView)).Get("/audit-logs", auditlogs.Index).Name("auditlogs.index")

	// Admin Branding Settings (configurable logo, brand name, tagline & brand colors; gated by branding.manage)
	branding := admin.Middleware(rbac.Permission(models.PermissionBrandingManage))
	branding.Get("/branding", adminbranding.Show).Name("branding.show")
	branding.Match([]string{http.MethodPut, http.MethodPatch}, "/branding", adminbranding.Update).Name("branding.update")
	branding.Post("/branding/logo", adminbranding.UploadLogo).Name("branding.logo.upload")
	branding.Delete("/branding/logo", adminbranding.RemoveLogo).Name("branding.logo.remove")
	branding.Post("/branding/reset", adminbranding.Reset).Name("branding.reset")

	// SuperAdmin-only Admin Management & Per-Admin Permission Toggles
	superOnly := admin.Middleware(rbac.Role(models.RoleSuperAdmin))
	superOnly.Get("/admins", superadmin.Index).Name("admins.index")
	superOnly.Post("/admins", superadmin.Store).Name("admins.store")
	superOnly.Match([]string{http.MethodPut, http.MethodPatch}, "/admins/{admin}", superadmin.Update).Name("admins.update")
	superOnly.Delete("/admins/{admin}", superadmin.Destroy).Name("admins.destroy")

	hotelier := authenticated.Prefix("/hotelier").Name("hotelier.").Middleware(rbac.Role(models.RoleHotelier))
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

	// Hotels CRUD (both Admin and Hotelier can onboard/view; Hotelier controls updates/deletes)
	authenticated.Middleware(rbac.Permission(models.PermissionHotelView)).Resource("hotels", routing.Resource{
		Index: hotels.Index,
		Show:  hotels.Show,
	})
	authenticated.Middleware(rbac.Permission(models.PermissionHotelCreate)).Resource("hotels", routing.Resource{
		Store: hotels.Store,
	})
	authenticated.Middleware(rbac.Permission(models.PermissionHotelUpdate)).Resource("hotels", routing.Resource{
		Update: hotels.Update,
	})
	authenticated.Middleware(rbac.Permission(models.PermissionHotelDelete)).Resource("hotels", routing.Resource{
		Destroy: hotels.Destroy,
	})

	// Hotel media uploads & gallery ordering (owning Hotelier only)
	hotelMedia := authenticated.Prefix("/hotels/{hotel}/media").Name("hotels.media.").Middleware(rbac.Permission(models.PermissionHotelUpdate))
	hotelMedia.Post("/featured", hotelmedia.UploadFeatured).Name("featured")
	hotelMedia.Delete("/featured", hotelmedia.DestroyFeatured).Name("featured.destroy")
	hotelMedia.Post("/gallery", hotelmedia.StoreGallery).Name("gallery.store")
	hotelMedia.Put("/gallery/order", hotelmedia.ReorderGallery).Name("gallery.reorder")
	hotelMedia.Delete("/gallery/{image}", hotelmedia.DestroyGallery).Name("gallery.destroy")

	// Room types under a hotel (Admin read-only oversight; Hotelier manages own room types & base rates)
	hotelRoomTypes := authenticated.Prefix("/hotels/{hotel}").Name("hotels.")
	hotelRoomTypes.Middleware(rbac.Permission(models.PermissionHotelView)).Resource("room-types", routing.Resource{
		Index: roomtypes.Index,
		Show:  roomtypes.Show,
	})
	hotelRoomTypes.Middleware(rbac.Permission(models.PermissionHotelUpdate)).Resource("room-types", routing.Resource{
		Store:   roomtypes.Store,
		Update:  roomtypes.Update,
		Destroy: roomtypes.Destroy,
	})
	hotelRoomTypes.Middleware(rbac.Permission(models.PermissionHotelUpdate)).Match(
		[]string{http.MethodPut, http.MethodPatch},
		"/room-types/{room_type}/booking-mode",
		roomtypes.UpdateBookingMode,
	).Name("room-types.booking-mode")

	// Daily room inventory, pricing & platform allotment (Admin read-only; Hotelier sets rates & allotment directly)
	roomInventory := authenticated.Prefix("/hotels/{hotel}/room-types/{room_type}").Name("hotels.room-types.")
	roomInventory.Middleware(rbac.Permission(models.PermissionHotelView)).Get("/inventory", roominventories.Index).Name("inventory.index")
	roomInventory.Middleware(rbac.Permission(models.PermissionHotelUpdate)).Put("/inventory", roominventories.Upsert).Name("inventory.upsert")
	roomInventory.Middleware(rbac.Permission(models.PermissionHotelUpdate)).Delete("/inventory/{inventory}", roominventories.Destroy).Name("inventory.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
