package superadmin

import (
"errors"
"fmt"
"net/http"
"strings"

"go.laravel.com/inertia"
"go.laravel.com/validation"
"go.laravel.com/validation/rule"
"go.laravel.com/web"

"app/audit"
"app/models"
"app/services"
)

type CreateAdminForm struct {
Name             string   `json:"name"`
Email            string   `json:"email"`
Password         string   `json:"password"`
Role             string   `json:"role"`
Permissions      []string `json:"permissions"`
HotelScope       string   `json:"hotel_scope"`
AssignedHotelIDs []int64  `json:"assigned_hotel_ids"`
}

func (f *CreateAdminForm) Rules() validation.Rules {
return validation.For(f,
rule.Field(&f.Name, rule.Required, rule.Max(255)),
rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
rule.Field(&f.Password, rule.Required, rule.Min(8)),
)
}

func Store(r *web.Request) *web.Response {
form, err := r.Validate[CreateAdminForm]()
if err != nil {
return web.Fail(err)
}
newID, targetRole, scope, err := services.From(r).AdminCore.CreateAdmin(r, services.AdminAccountInput{
Name: form.Name, Email: form.Email, Role: form.Role, HotelScope: form.HotelScope,
Permissions: form.Permissions, AssignedHotelIDs: form.AssignedHotelIDs,
}, form.Password)
if err != nil {
var ve *services.ValidationError
if errors.As(err, &ve) {
return web.Invalid(ve.Field, ve.Message)
}
return web.Fail(err)
}
email := strings.TrimSpace(strings.ToLower(form.Email))
action, flash := "admin.created", "New Admin account created with selected permissions."
summary := fmt.Sprintf("SuperAdmin created Admin %s (%s) [scope: %s, %d perms]", strings.TrimSpace(form.Name), email, scope, len(form.Permissions))
if targetRole == models.RoleSuperAdmin {
action, flash = "superadmin.created", "New SuperAdmin account created with full global access."
summary = fmt.Sprintf("SuperAdmin created SuperAdmin %s (%s) with full global access", strings.TrimSpace(form.Name), email)
}
audit.Record(r, audit.Entry{
EntityType: "admin_user", EntityID: audit.Int64Ptr(newID), Action: action, Summary: summary,
NewValues: map[string]any{"name": strings.TrimSpace(form.Name), "email": email, "role": targetRole, "hotel_scope": scope, "permissions": form.Permissions, "assigned_hotel_ids": form.AssignedHotelIDs},
})
if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
return web.JSON(map[string]any{"id": newID, "role": targetRole, "message": flash}).WithStatus(http.StatusCreated)
}
inertia.Flash(r, "success", flash)
return web.Redirect("/admin/admins")
}