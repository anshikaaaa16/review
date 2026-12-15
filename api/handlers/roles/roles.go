package roles

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/services"
)

type RoleForm struct {
	Name         string   `json:"name"`
	Description  *string  `json:"description"`
	PortalAccess string   `json:"portal_access"`
	IsSuperAdmin bool     `json:"is_superadmin"`
	Permissions  []string `json:"permissions"`
}

func (f *RoleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(64)),
		rule.Field(&f.Description, rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		roleRows, allPerms, err := services.From(r).Roles.List(r)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"roles": roleRows, "all_permissions": allPerms})
	}
	data, err := services.From(r).Users.List(r, services.UserFilter{})
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Admins/Index", inertia.Props{
		"admins":            data.Admins,
		"allUsers":          data.Users,
		"paginatedUsers":    data.PaginatedUsers,
		"pagination":        data.Pagination,
		"roles":             data.RoleRows,
		"allRoles":          data.AllRoles,
		"allPermissions":    data.AllPermissions,
		"everyPermission":   data.AllPermissions,
		"defaultAdminPerms": data.DefaultAdminPerms,
		"roleDefaultPerms":  data.RoleDefaultPerms,
		"allHotels":         data.AllHotels,
		"initialTab":        "roles",
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RoleForm]()
	if err != nil {
		return web.Fail(err)
	}
	created, err := services.From(r).Roles.Create(r, services.RoleInput{
		Name: form.Name, Description: form.Description, PortalAccess: form.PortalAccess,
		IsSuperAdmin: form.IsSuperAdmin, Permissions: form.Permissions,
	})
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "role", EntityID: audit.Int64Ptr(created.ID), Action: "role.created",
		Summary:   fmt.Sprintf("Created role %s (portal: %s, superadmin: %v)", created.Name, created.PortalAccess, created.IsSuperAdmin),
		NewValues: map[string]any{"name": created.Name, "portal_access": created.PortalAccess, "is_superadmin": created.IsSuperAdmin, "permissions": form.Permissions},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"role": created, "message": "Role created."}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "success", "New RBAC role created.")
	return web.Redirect("/admin/users?tab=roles")
}

func Update(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("role"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[RoleForm]()
	if err != nil {
		return web.Fail(err)
	}
	updated, err := services.From(r).Roles.Update(r, id, services.RoleInput{
		Name: form.Name, Description: form.Description, PortalAccess: form.PortalAccess,
		IsSuperAdmin: form.IsSuperAdmin, Permissions: form.Permissions,
	})
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "role", EntityID: audit.Int64Ptr(updated.ID), Action: "role.updated",
		Summary:   fmt.Sprintf("Updated role %s (portal: %s, %d permissions)", updated.Name, updated.PortalAccess, len(form.Permissions)),
		NewValues: map[string]any{"name": updated.Name, "portal_access": updated.PortalAccess, "is_superadmin": updated.IsSuperAdmin, "permissions": form.Permissions},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"role": updated, "message": "Role updated."})
	}
	inertia.Flash(r, "success", "RBAC role updated.")
	return web.Redirect("/admin/users?tab=roles")
}

func Destroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("role"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	deleted, err := services.From(r).Roles.Delete(r, id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "role", EntityID: audit.Int64Ptr(deleted.ID), Action: "role.deleted",
		Summary:   fmt.Sprintf("Deleted role %s", deleted.Name),
		OldValues: map[string]any{"name": deleted.Name, "portal_access": deleted.PortalAccess},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "RBAC role deleted.")
	return web.Redirect("/admin/users?tab=roles")
}
