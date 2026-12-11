package feature_test

import (
	"testing"

	"app/models"
	"app/tests"
)

func TestAccountSettingsAndPasswordChangeForAdminHotelierAndAgent(t *testing.T) {
	client := tests.New(t)
	client.Seed("database")

	// 1. Admin changes own profile & password on /account
	admin := createUserWithRole(t, client, models.RoleAdmin)
	client.ActingAs(&admin).PatchJSON("/account", map[string]any{
		"name":  "Updated Admin Name",
		"email": admin.Email,
	}).AssertOK()

	// Wrong current password rejected
	client.ActingAs(&admin).PutJSON("/account/password", map[string]any{
		"current_password":      "wrong-pass",
		"password":              "newadminpass123",
		"password_confirmation": "newadminpass123",
	}).AssertUnprocessable()

	// Valid password change succeeds
	client.ActingAs(&admin).PutJSON("/account/password", map[string]any{
		"current_password":      "password",
		"password":              "newadminpass123",
		"password_confirmation": "newadminpass123",
	}).AssertOK()

	// 2. Hotelier changes password on /account
	hotelier := createUserWithRole(t, client, models.RoleHotelier)
	client.ActingAs(&hotelier).PutJSON("/account/password", map[string]any{
		"current_password":      "password",
		"password":              "newhotelierpass123",
		"password_confirmation": "newhotelierpass123",
	}).AssertOK()

	// 3. Travel Agent updates profile & changes password via REST API (/api/v1/auth/profile & /api/v1/auth/password)
	loginRes := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "agent@example.com",
		"password": "password",
	}).AssertOK().JSON[struct {
		Token string `json:"token"`
	}]()

	authHeader := "Bearer " + loginRes.Token
	client.WithHeader("Authorization", authHeader).PutJSON("/api/v1/auth/profile", map[string]any{
		"name":          "Rohan Kapoor",
		"agency_name":   "Skyline Holidays Elite",
		"contact_phone": "+91 98100 55555",
		"city":          "Mumbai",
		"country":       "India",
	}).AssertOK().AssertJSONPath("agency.agency_name", "Skyline Holidays Elite")

	// Wrong current password rejected for agent
	client.WithHeader("Authorization", authHeader).PutJSON("/api/v1/auth/password", map[string]any{
		"current_password":      "badpass",
		"password":              "newagentpass123",
		"password_confirmation": "newagentpass123",
	}).AssertUnprocessable()

	// Valid password change succeeds and new password works for login
	client.WithHeader("Authorization", authHeader).PutJSON("/api/v1/auth/password", map[string]any{
		"current_password":      "password",
		"password":              "newagentpass123",
		"password_confirmation": "newagentpass123",
	}).AssertOK()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "agent@example.com",
		"password": "newagentpass123",
	}).AssertOK()
}
