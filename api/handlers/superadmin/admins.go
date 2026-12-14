package superadmin

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Index(r *web.Request) *web.Response {
	data, err := services.From(r).AdminCore.ListAdmins(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{
			"admins":              data.Admins,
			"all_users":           data.AllUsers,
			"all_roles":           data.AllRoles,
			"all_permissions":     data.AllPermissions,
			"every_permission":    data.EveryPermission,
			"default_admin_perms": data.DefaultAdminPerms,
			"role_default_perms":  data.RoleDefaultPerms,
			"all_hotels":          data.AllHotels,
		})
	}
	return inertia.Render("Admin/Admins/Index", inertia.Props{
		"admins":            data.Admins,
		"allUsers":          data.AllUsers,
		"allRoles":          data.AllRoles,
		"allPermissions":    data.AllPermissions,
		"everyPermission":   data.EveryPermission,
		"defaultAdminPerms": data.DefaultAdminPerms,
		"roleDefaultPerms":  data.RoleDefaultPerms,
		"allHotels":         data.AllHotels,
	})
}
