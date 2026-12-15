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

type PermissionForm struct {
	Name        string  `json:"name"`
	Module      string  `json:"module"`
	Description *string `json:"description"`
}

func (f *PermissionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Module, rule.Max(64)),
		rule.Field(&f.Description, rule.Max(500)),
	)
}

func StorePermission(r *web.Request) *web.Response {
	form, err := r.Validate[PermissionForm]()
	if err != nil {
		return web.Fail(err)
	}
	created, err := services.From(r).Roles.CreatePermission(r, services.PermissionInput{
		Name: form.Name, Module: form.Module, Description: form.Description,
	})
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "permission", EntityID: audit.Int64Ptr(created.ID), Action: "permission.created",
		Summary:   fmt.Sprintf("Created permission %s (module: %s)", created.Name, created.Module),
		NewValues: map[string]any{"name": created.Name, "module": created.Module, "description": created.Description},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"permission": created, "message": "Permission created."}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "success", "Permission created and available across all roles and users.")
	return web.Redirect("/admin/users?tab=permissions")
}

func UpdatePermission(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("permission"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[PermissionForm]()
	if err != nil {
		return web.Fail(err)
	}
	updated, err := services.From(r).Roles.UpdatePermission(r, id, services.PermissionInput{
		Name: form.Name, Module: form.Module, Description: form.Description,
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
		EntityType: "permission", EntityID: audit.Int64Ptr(updated.ID), Action: "permission.updated",
		Summary:   fmt.Sprintf("Updated permission %s (module: %s)", updated.Name, updated.Module),
		NewValues: map[string]any{"name": updated.Name, "module": updated.Module, "description": updated.Description},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"permission": updated, "message": "Permission updated."})
	}
	inertia.Flash(r, "success", "Permission updated.")
	return web.Redirect("/admin/users?tab=permissions")
}

func DestroyPermission(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("permission"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	deleted, err := services.From(r).Roles.DeletePermission(r, id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "permission", EntityID: audit.Int64Ptr(deleted.ID), Action: "permission.deleted",
		Summary:   fmt.Sprintf("Deleted permission %s", deleted.Name),
		OldValues: map[string]any{"name": deleted.Name, "module": deleted.Module},
	})
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Permission deleted.")
	return web.Redirect("/admin/users?tab=permissions")
}
