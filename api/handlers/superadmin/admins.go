package superadmin

import (
"go.laravel.com/inertia"
"go.laravel.com/web"

"app/services"
)

func Index(r *web.Request) *web.Response {
rows, allPerms, defaultPerms, allHotels, err := services.From(r).AdminCore.ListAdmins(r)
if err != nil {
return web.Fail(err)
}
if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
return web.JSON(map[string]any{
"admins": rows, "all_permissions": allPerms,
"default_admin_perms": defaultPerms, "all_hotels": allHotels,
})
}
return inertia.Render("Admin/Admins/Index", inertia.Props{
"admins": rows, "allPermissions": allPerms,
"defaultAdminPerms": defaultPerms, "allHotels": allHotels,
})
}