package feature_test

import (
	"net/http"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/rbac"
	"app/tests"
)

func createUserWithRole(t *testing.T, client *laraveltest.Client, roleName string) models.User {
	t.Helper()

	roleID, err := db.SelectOne[int64](client.Context(), "SELECT id FROM roles WHERE name = ?", roleName)
	if err != nil {
		t.Fatalf("finding role %s: %v", roleName, err)
	}

	return client.Create(factories.User, func(u *models.User) {
		u.RoleID = &roleID
	})
}

func TestGuestsCannotAccessProtectedRoutes(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	client.GetJSON("/me").AssertStatus(http.StatusUnauthorized)
	client.GetJSON("/admin/dashboard").AssertStatus(http.StatusUnauthorized)
	client.GetJSON("/hotelier/dashboard").AssertStatus(http.StatusUnauthorized)
}

func TestUserWithoutRoleIsForbiddenFromRoleRoutes(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	user := client.Create(factories.User, func(u *models.User) {
		u.RoleID = nil
	})

	client.ActingAs(&user).GetJSON("/me").
		AssertOK().
		AssertJSONPath("role", "")

	client.ActingAs(&user).GetJSON("/admin/dashboard").AssertForbidden()
	client.ActingAs(&user).GetJSON("/hotelier/dashboard").AssertForbidden()
}

func TestAdminAndHotelierRoleProtection(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelier := createUserWithRole(t, client, models.RoleHotelier)

	client.ActingAs(&admin).GetJSON("/admin/dashboard").
		AssertOK().
		AssertJSONPath("message", "Admin dashboard").
		AssertJSONPath("role", models.RoleAdmin)

	client.ActingAs(&admin).GetJSON("/hotelier/dashboard").AssertForbidden()

	client.ActingAs(&hotelier).GetJSON("/hotelier/dashboard").
		AssertOK().
		AssertJSONPath("message", "Hotelier dashboard").
		AssertJSONPath("role", models.RoleHotelier)

	client.ActingAs(&hotelier).GetJSON("/admin/dashboard").AssertForbidden()
}

func TestDatabaseRolePermissionsAndLiveUpdates(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")
	ctx := client.Context()

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelier := createUserWithRole(t, client, models.RoleHotelier)

	adminPerms, err := rbac.UserPermissions(ctx, &admin)
	if err != nil {
		t.Fatalf("loading admin permissions: %v", err)
	}
	wantAdmin := []string{
		models.PermissionAgentCreate,
		models.PermissionAgentDelete,
		models.PermissionAgentUpdate,
		models.PermissionAgentView,
		models.PermissionAuditView,
		models.PermissionBookingApprove,
		models.PermissionBookingCancel,
		models.PermissionBookingView,
		models.PermissionBrandingManage,
		models.PermissionHotelCreate,
		models.PermissionHotelDelete,
		models.PermissionHotelView,
		models.PermissionHotelierCreate,
		models.PermissionHotelierDelete,
		models.PermissionHotelierUpdate,
		models.PermissionHotelierView,
	}
	if !slices.Equal(adminPerms, wantAdmin) {
		t.Fatalf("admin permissions = %v, want %v", adminPerms, wantAdmin)
	}

	hotelierPerms, err := rbac.UserPermissions(ctx, &hotelier)
	if err != nil {
		t.Fatalf("loading hotelier permissions: %v", err)
	}
	wantHotelier := []string{
		models.PermissionBookingApprove,
		models.PermissionBookingView,
		models.PermissionHotelCreate,
		models.PermissionHotelDelete,
		models.PermissionHotelUpdate,
		models.PermissionHotelView,
	}
	if !slices.Equal(hotelierPerms, wantHotelier) {
		t.Fatalf("hotelier permissions = %v, want %v", hotelierPerms, wantHotelier)
	}

	if allowed, err := auth.Allows(ctx, &admin, rbac.Can(models.PermissionHotelierCreate)); err != nil || !allowed {
		t.Fatalf("expected admin to have %s (allowed=%v, err=%v)", models.PermissionHotelierCreate, allowed, err)
	}
	if allowed, err := auth.Allows(ctx, &admin, rbac.Can(models.PermissionHotelUpdate)); err != nil || allowed {
		t.Fatalf("expected admin NOT to have %s (allowed=%v, err=%v)", models.PermissionHotelUpdate, allowed, err)
	}

	if allowed, err := auth.Allows(ctx, &hotelier, rbac.Can(models.PermissionHotelUpdate)); err != nil || !allowed {
		t.Fatalf("expected hotelier to have %s (allowed=%v, err=%v)", models.PermissionHotelUpdate, allowed, err)
	}
	if allowed, err := auth.Allows(ctx, &hotelier, rbac.Can(models.PermissionHotelierView)); err != nil || allowed {
		t.Fatalf("expected hotelier NOT to have %s (allowed=%v, err=%v)", models.PermissionHotelierView, allowed, err)
	}

	_, err = db.Exec(ctx, `
		DELETE FROM role_permissions
		WHERE role_id = ?
		  AND permission_id = (SELECT id FROM permissions WHERE name = ?)
	`, *hotelier.RoleID, models.PermissionHotelDelete)
	if err != nil {
		t.Fatalf("revoking permission: %v", err)
	}

	if allowed, err := auth.Allows(ctx, &hotelier, rbac.Can(models.PermissionHotelDelete)); err != nil || allowed {
		t.Fatalf("expected revoked permission %s to be denied (allowed=%v, err=%v)", models.PermissionHotelDelete, allowed, err)
	}
}

func TestLoginAndLogoutPreserveRoleRedirects(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelier := createUserWithRole(t, client, models.RoleHotelier)

	client.Post("/login", url.Values{
		"email":    {admin.Email},
		"password": {"password"},
	}).AssertRedirect("/admin/dashboard").AssertAuthenticatedAs(&admin)

	client.GetJSON("/admin/dashboard").AssertOK().AssertJSONPath("role", models.RoleAdmin)
	client.GetJSON("/hotelier/dashboard").AssertForbidden()

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.GetJSON("/admin/dashboard").AssertStatus(http.StatusUnauthorized)

	client.Post("/login", url.Values{
		"email":    {hotelier.Email},
		"password": {"password"},
	}).AssertRedirect("/hotelier/dashboard").AssertAuthenticatedAs(&hotelier)

	client.GetJSON("/hotelier/dashboard").AssertOK().AssertJSONPath("role", models.RoleHotelier)
	client.GetJSON("/admin/dashboard").AssertForbidden()

	// User without a role is rejected with 403 and remains guest.
	noRole := client.Create(factories.User, func(u *models.User) {
		u.RoleID = nil
	})
	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.Post("/login", url.Values{
		"email":    {noRole.Email},
		"password": {"password"},
	}).AssertForbidden().AssertGuest()
}
