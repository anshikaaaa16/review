package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestHotelierProfileManagement(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelier := createUserWithRole(t, client, models.RoleHotelier)
	otherHotelier := createUserWithRole(t, client, models.RoleHotelier)

	client.GetJSON("/hotelier/profile").AssertStatus(http.StatusUnauthorized)
	client.ActingAs(&admin).GetJSON("/hotelier/profile").AssertForbidden()

	client.ActingAs(&hotelier).GetJSON("/hotelier/profile").
		AssertOK().
		AssertJSONPath("profile.email", hotelier.Email).
		AssertJSONPath("role", models.RoleHotelier)

	client.ActingAs(&hotelier).PatchJSON("/hotelier/profile", map[string]any{
		"name":    "Sunset Resort Owner",
		"email":   "Owner@SunsetResort.com",
		"role_id": *admin.RoleID,
	}).AssertOK().
		AssertJSONPath("profile.name", "Sunset Resort Owner").
		AssertJSONPath("profile.email", "owner@sunsetresort.com")

	updated, err := model.Find[models.User](client.Context(), hotelier.ID)
	if err != nil {
		t.Fatalf("reloading hotelier: %v", err)
	}
	if updated.RoleID == nil || *updated.RoleID != *hotelier.RoleID {
		t.Fatalf("expected role_id to remain %d, got %v", *hotelier.RoleID, updated.RoleID)
	}

	client.ActingAs(&updated).PatchJSON("/hotelier/profile", map[string]any{
		"email": otherHotelier.Email,
	}).AssertStatus(http.StatusUnprocessableEntity)

	client.ActingAs(&updated).PutJSON("/hotelier/profile/password", map[string]any{
		"current_password":      "wrongpass",
		"password":              "newpassword123",
		"password_confirmation": "newpassword123",
	}).AssertStatus(http.StatusUnprocessableEntity)

	client.ActingAs(&updated).PutJSON("/hotelier/profile/password", map[string]any{
		"current_password":      "password",
		"password":              "newpassword123",
		"password_confirmation": "newpassword123",
	}).AssertOK()

	client.Post("/login", url.Values{
		"email":    {"owner@sunsetresort.com"},
		"password": {"newpassword123"},
	}).AssertRedirect("/hotelier/dashboard")
}
