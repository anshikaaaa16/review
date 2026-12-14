package feature_test

import (
	"strconv"
	"testing"

	"app/models"
	"app/tests"
)

func TestInertiaFrontendPagesRenderWithRoleProps(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelier := createUserWithRole(t, client, models.RoleHotelier)

	// Guest sees Login page and gets redirected to /login from protected browser routes.
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/admin/dashboard").AssertRedirect("/login")
	client.Get("/hotels").AssertRedirect("/login")

	// Admin Inertia pages.
	client.ActingAs(&admin).Get("/admin/dashboard").
		AssertOK().
		AssertInertia("Admin/Dashboard").
		AssertProp("auth.role", models.RoleAdmin)

	client.ActingAs(&admin).Get("/admin/hoteliers").
		AssertOK().
		AssertInertia("Admin/Hoteliers/Index")

	client.ActingAs(&admin).Get("/hotels").
		AssertOK().
		AssertInertia("Hotels/Index")

	// Hotelier Inertia pages.
	client.ActingAs(&hotelier).Get("/hotelier/dashboard").
		AssertOK().
		AssertInertia("Hotelier/Dashboard").
		AssertProp("auth.role", models.RoleHotelier)

	client.ActingAs(&hotelier).Get("/hotelier/profile").
		AssertOK().
		AssertInertia("Hotelier/Profile")

	hotel := client.ActingAs(&hotelier).PostJSON("/hotels", map[string]any{
		"name":    "Palm Grove Resort",
		"address": "10 Coast Rd",
		"city":    "Kochi",
		"country": "India",
		"phone":   "+91 98200 10001",
		"email":   "palmgrove@example.com",
	}).AssertCreated().JSON[struct {
		Hotel models.Hotel `json:"hotel"`
	}]().Hotel

	hotelPath := "/hotels/" + strconv.FormatInt(hotel.ID, 10)

	client.ActingAs(&hotelier).Get(hotelPath).
		AssertOK().
		AssertInertia("Hotels/Show").
		AssertProp("canManage", true)

	client.ActingAs(&admin).Get(hotelPath).
		AssertOK().
		AssertInertia("Hotels/Show").
		AssertProp("canManage", false)
}
