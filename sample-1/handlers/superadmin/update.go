package superadmin

import (
"errors"
"fmt"
"strconv"
"strings"

"go.laravel.com/inertia"
"go.laravel.com/validation"
"go.laravel.com/validation/rule"
"go.laravel.com/web"

"app/audit"
"app/models"
"app/services"
)

type UpdateAdminForm struct {
Name             string   `json:"name"`
Email            string   `json:"email"`
Password         *string  `json:"password"`
Role             string   `json:"role"`
Permissions      []string `json:"permissions"`
HotelScope       string   `json:"hotel_scope"`
AssignedHotelIDs []int64  `json:"assigned_hotel_ids"`
}

func (f *UpdateAdminForm) Rules() validation.Rules {
return validation.For(f,
rule.Field(&f.Name, rule.Required, rule.Max(255)),
rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
)
}

func Update(r *web.Request) *web.Response {
adminID, err := strconv.ParseInt(r.PathValue("admin"), 10, 64)
if err != nil || adminID <= 0 {
return web.Abort(404)
}
form, err := r.Validate[UpdateAdminForm]()
if err != nil {
return web.Fail(err)
}
oldSnap, targetRole, scope, assigned, err := services.From(r).AdminCore.UpdateAdmin(r, adminID, services.AdminAccountInput{
Name: form.Name, Email: form.Email, Password: form.Password, Role: form.Role,
HotelScope: form.HotelScope, Permissions: form.Permissions, AssignedHotelIDs: form.AssignedHotelIDs,
})
if err != nil {
if errors.Is(err, services.ErrNotFound) {
return web.Abort(404)
}
var ve *services.ValidationError
if errors.As(err, &ve) {
return web.Invalid(ve.Field, ve.Message)
}
return web.Fail(err)
}
email := strings.TrimSpace(strings.ToLower(form.Email))
audit.Record(r, audit.Entry{
EntityType: "admin_user", EntityID: audit.Int64Ptr(adminID), Action: "admin.permissions_updated",
Summary:   fmt.Sprintf("Updated %s %s (%s) [scope: %s]", targetRole, strings.TrimSpace(form.Name), email, scope),
OldValues: oldSnap,
NewValues: map[string]any{"name": strings.TrimSpace(form.Name), "email": email, "role": targetRole, "permissions": form.Permissions, "hotel_scope": scope, "assigned_hotel_ids": assigned},
})
if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
return web.JSON(map[string]any{"message": "Account updated."})
}
inertia.Flash(r, "success", "Admin / SuperAdmin account updated.")
return web.Redirect("/admin/admins")
}

func Destroy(r *web.Request) *web.Response {
adminID, err := strconv.ParseInt(r.PathValue("admin"), 10, 64)
if err != nil || adminID <= 0 {
return web.Abort(404)
}
target, role, err := services.From(r).AdminCore.DeleteAdmin(r, models.CurrentUser(r), adminID)
if err != nil {
if errors.Is(err, services.ErrNotFound) {
return web.Abort(404)
}
var ve *services.ValidationError
if errors.As(err, &ve) {
return web.Invalid(ve.Field, ve.Message)
}
return web.Fail(err)
}
audit.Record(r, audit.Entry{
EntityType: "admin_user", EntityID: audit.Int64Ptr(target.ID), Action: "admin.deleted",
Summary:   fmt.Sprintf("Deleted Admin account %s (%s)", target.Name, target.Email),
OldValues: map[string]any{"name": target.Name, "email": target.Email, "role": role},
})
if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
return web.NoContent()
}
inertia.Flash(r, "success", "Account deleted.")
return web.Redirect("/admin/admins")
}