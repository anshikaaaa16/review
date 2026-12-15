package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestUsersModuleReadFilterDowngradeSuperAdminDeletionAndDynamicRoles(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	super1 := createUserWithRole(t, client, "superadmin")
	admin1 := createUserWithRole(t, client, "admin")

	// 1. Create a 2nd SuperAdmin via canonical /admin/users route
	sa2Resp := client.ActingAs(&super1).PostJSON("/admin/users", map[string]any{
		"name":     "Second SuperAdmin",
		"email":    "second-sa@example.com",
		"password": "password123",
		"role":     "superadmin",
	}).AssertCreated().JSON[struct {
		ID   int64  `json:"id"`
		Role string `json:"role"`
	}]()

	// 2. Read / View single user (GET /admin/users/{user})
	client.ActingAs(&super1).GetJSON(fmt.Sprintf("/admin/users/%d", sa2Resp.ID)).
		AssertOK().
		AssertJSONPath("user.email", "second-sa@example.com").
		AssertJSONPath("user.is_superadmin", true)

	// 3. Server-side Search & Filter (GET /admin/users?q=&role=&permission=)
	filtered := client.ActingAs(&super1).GetJSON("/admin/users?q=second-sa&role=superadmin").
		AssertOK().JSON[struct {
		Users []struct {
			Email string `json:"email"`
		} `json:"users"`
	}]()
	if len(filtered.Users) != 1 || filtered.Users[0].Email != "second-sa@example.com" {
		t.Fatalf("expected 1 filtered user, got %+v", filtered.Users)
	}

	// 4. Safe Role Downgrade: downgrade 2nd SuperAdmin -> admin succeeds when >=2 SuperAdmins exist
	client.ActingAs(&super1).PatchJSON(fmt.Sprintf("/admin/users/%d", sa2Resp.ID), map[string]any{
		"name":        "Downgraded Admin",
		"email":       "second-sa@example.com",
		"role":        "admin",
		"permissions": []string{"booking.view"},
	}).AssertOK().AssertJSONPath("role", "admin")

	sa2User, err := model.Find[models.User](client.Context(), sa2Resp.ID)
	if err != nil {
		t.Fatalf("load downgraded user: %v", err)
	}
	// Cache was invalidated immediately: downgraded user no longer has admin.view
	client.ActingAs(&sa2User).GetJSON("/admin/users").AssertForbidden()

	// Cannot downgrade the last remaining SuperAdmin (super1)
	client.ActingAs(&super1).PatchJSON(fmt.Sprintf("/admin/users/%d", super1.ID), map[string]any{
		"name":  super1.Name,
		"email": super1.Email,
		"role":  "admin",
	}).AssertUnprocessable()

	// 5. Dynamic DB Role CRUD (/admin/roles) — brand new role "finance" with zero hardcoded Go code!
	roleRes := client.ActingAs(&super1).PostJSON("/admin/roles", map[string]any{
		"name":          "finance",
		"description":   "Finance & B2B audit reviewers",
		"portal_access": "admin",
		"is_superadmin": false,
		"permissions":   []string{"booking.view", "audit.view"},
	}).AssertCreated().JSON[struct {
		Role models.Role `json:"role"`
	}]()

	// Create a user with the brand-new DB role "finance"
	finRes := client.ActingAs(&super1).PostJSON("/admin/users", map[string]any{
		"name":        "Finance Lead",
		"email":       "finance@example.com",
		"password":    "password123",
		"role":        "finance",
		"permissions": []string{"booking.view", "audit.view"},
	}).AssertCreated().JSON[struct {
		ID   int64  `json:"id"`
		Role string `json:"role"`
	}]()
	if finRes.Role != "finance" {
		t.Fatalf("expected finance role, got %q", finRes.Role)
	}
	finUser, _ := model.Find[models.User](client.Context(), finRes.ID)

	// Finance user accesses Admin dashboard, Bookings, Audit Trail -> 200 OK; Hoteliers -> 403 Forbidden!
	client.ActingAs(&finUser).GetJSON("/admin/dashboard").AssertOK()
	client.ActingAs(&finUser).GetJSON("/admin/bookings").AssertOK()
	client.ActingAs(&finUser).GetJSON("/admin/audit-logs").AssertOK()
	client.ActingAs(&finUser).GetJSON("/admin/hoteliers").AssertForbidden()

	// Cannot delete "finance" role while Finance Lead is assigned
	client.ActingAs(&super1).DeleteJSON(fmt.Sprintf("/admin/roles/%d", roleRes.Role.ID)).AssertUnprocessable()

	// Delete Finance Lead (and regular admin1), then deleting unused "finance" role succeeds
	client.ActingAs(&super1).DeleteJSON(fmt.Sprintf("/admin/users/%d", finUser.ID)).AssertNoContent()
	client.ActingAs(&super1).DeleteJSON(fmt.Sprintf("/admin/users/%d", admin1.ID)).AssertNoContent()
	client.ActingAs(&super1).DeleteJSON(fmt.Sprintf("/admin/roles/%d", roleRes.Role.ID)).AssertNoContent()

	// 6. Dynamic Permission CRUD (/admin/permissions) + Pagination (GET /admin/users?page=1&per_page=1)
	permRes := client.ActingAs(&super1).PostJSON("/admin/permissions", map[string]any{
		"name":        "reports.export",
		"module":      "reports",
		"description": "Export revenue reports",
	}).AssertCreated().JSON[struct {
		Permission models.Permission `json:"permission"`
	}]()
	if permRes.Permission.Name != "reports.export" {
		t.Fatalf("expected reports.export permission, got %q", permRes.Permission.Name)
	}
	client.ActingAs(&super1).PatchJSON(fmt.Sprintf("/admin/permissions/%d", permRes.Permission.ID), map[string]any{
		"name":        "reports.export",
		"module":      "reports",
		"description": "Export CSV revenue reports",
	}).AssertOK()
	client.ActingAs(&super1).DeleteJSON(fmt.Sprintf("/admin/permissions/%d", permRes.Permission.ID)).AssertNoContent()

	paged := client.ActingAs(&super1).GetJSON("/admin/users?page=1&per_page=1").AssertOK().JSON[struct {
		Pagination struct {
			Page     int `json:"page"`
			PerPage  int `json:"per_page"`
			Total    int `json:"total"`
			LastPage int `json:"last_page"`
		} `json:"pagination"`
		PaginatedUsers []any `json:"paginated_users"`
	}]()
	if paged.Pagination.PerPage != 1 || len(paged.PaginatedUsers) != 1 || paged.Pagination.Total < 2 {
		t.Fatalf("unexpected pagination result: %+v (len=%d)", paged.Pagination, len(paged.PaginatedUsers))
	}
}
