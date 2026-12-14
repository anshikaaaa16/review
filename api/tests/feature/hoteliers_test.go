package feature_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/rbac"
	"app/tests"
)

func TestAdminHotelierCRUDAndPermissions(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	admin := createUserWithRole(t, client, "admin")
	otherAdmin := createUserWithRole(t, client, "admin")
	hotelier := createUserWithRole(t, client, "hotelier")

	client.GetJSON("/admin/hoteliers").AssertStatus(http.StatusUnauthorized)

	client.ActingAs(&hotelier).GetJSON("/admin/hoteliers").AssertForbidden()
	client.ActingAs(&hotelier).PostJSON("/admin/hoteliers", map[string]any{
		"name":     "Blocked",
		"email":    "blocked@example.com",
		"password": "password123",
	}).AssertForbidden()

	res := client.ActingAs(&admin).PostJSON("/admin/hoteliers", map[string]any{
		"name":     "Grand Palace Manager",
		"email":    "Manager@GrandPalace.com",
		"password": "secretpassword",
	}).AssertCreated().
		AssertJSONPath("hotelier.name", "Grand Palace Manager").
		AssertJSONPath("hotelier.email", "manager@grandpalace.com")

	created := res.JSON[struct {
		Hotelier models.User `json:"hotelier"`
	}]()

	createdPath := "/admin/hoteliers/" + strconv.FormatInt(created.Hotelier.ID, 10)

	client.ActingAs(&admin).PostJSON("/admin/hoteliers", map[string]any{
		"name":     "Duplicate",
		"email":    "manager@grandpalace.com",
		"password": "secretpassword",
	}).AssertUnprocessable().AssertInvalid("email")

	indexRes := client.ActingAs(&admin).GetJSON("/admin/hoteliers").AssertOK()
	listed := indexRes.JSON[struct {
		Hoteliers []models.User `json:"hoteliers"`
	}]()
	for _, u := range listed.Hoteliers {
		if u.ID == admin.ID || u.ID == otherAdmin.ID {
			t.Fatalf("expected index to exclude admin users, found id=%d", u.ID)
		}
	}

	client.ActingAs(&admin).GetJSON(createdPath).
		AssertOK().
		AssertJSONPath("hotelier.email", "manager@grandpalace.com")

	adminPath := "/admin/hoteliers/" + strconv.FormatInt(otherAdmin.ID, 10)
	client.ActingAs(&admin).GetJSON(adminPath).AssertNotFound()
	client.ActingAs(&admin).PatchJSON(adminPath, map[string]any{"name": "Hacked"}).AssertNotFound()
	client.ActingAs(&admin).DeleteJSON(adminPath).AssertNotFound()

	client.ActingAs(&admin).PatchJSON(createdPath, map[string]any{
		"name":  "Updated Palace Manager",
		"email": "manager@grandpalace.com",
	}).AssertOK().
		AssertJSONPath("hotelier.name", "Updated Palace Manager")

	client.Post("/login", url.Values{
		"email":    {"manager@grandpalace.com"},
		"password": {"secretpassword"},
	}).AssertRedirect("/hotelier/dashboard")

	_, err := db.Exec(client.Context(), `
		DELETE FROM role_permissions
		WHERE role_id = ?
		  AND permission_id = (SELECT id FROM permissions WHERE name = ?)
	`, *admin.RoleID, "hotelier.delete")
	if err != nil {
		t.Fatalf("revoking hotelier.delete: %v", err)
	}
	rbac.InvalidateRole(*admin.RoleID)
	client.ActingAs(&admin).DeleteJSON(createdPath).AssertForbidden()

	_, err = db.Exec(client.Context(), `
		INSERT INTO role_permissions (role_id, permission_id, created_at, updated_at)
		SELECT ?, id, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM permissions WHERE name = ?
	`, *admin.RoleID, "hotelier.delete")
	if err != nil {
		t.Fatalf("re-granting hotelier.delete: %v", err)
	}
	rbac.InvalidateRole(*admin.RoleID)
	client.ActingAs(&admin).DeleteJSON(createdPath).AssertNoContent()
	client.AssertModelMissing(&created.Hotelier)
}
