package feature_test

import (
	"net/http"
	"strconv"
	"testing"

	"app/models"
	"app/tests"
)

func TestHotelsOnboardingCRUDAndOwnership(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelierA := createUserWithRole(t, client, models.RoleHotelier)
	hotelierB := createUserWithRole(t, client, models.RoleHotelier)

	// Guest is rejected.
	client.GetJSON("/hotels").AssertStatus(http.StatusUnauthorized)

	// Missing phone and email fail validation (422).
	client.ActingAs(&hotelierA).PostJSON("/hotels", map[string]any{
		"name":    "Missing Contact Hotel",
		"address": "12 Beach Road",
		"city":    "Goa",
		"country": "India",
	}).AssertUnprocessable().AssertInvalid("phone", "email")

	// Hotelier A creates two hotels (one hotelier manages multiple hotels; tampered hotelier_id is ignored).
	resA1 := client.ActingAs(&hotelierA).PostJSON("/hotels", map[string]any{
		"hotelier_id": hotelierB.ID,
		"name":        "Sunset Bay Resort",
		"address":     "12 Beach Road",
		"city":        "Goa",
		"country":     "India",
		"phone":       "+91 98200 11111",
		"email":       "sunset@example.com",
		"star_rating": 5,
	}).AssertCreated().
		AssertJSONPath("hotel.hotelier_id", hotelierA.ID).
		AssertJSONPath("hotel.name", "Sunset Bay Resort")

	hotelA1 := resA1.JSON[struct {
		Hotel models.Hotel `json:"hotel"`
	}]().Hotel

	client.ActingAs(&hotelierA).PostJSON("/hotels", map[string]any{
		"name":    "Hilltop Retreat",
		"address": "45 Pine Ridge",
		"city":    "Shimla",
		"country": "India",
		"phone":   "+91 98200 22222",
		"email":   "hilltop@example.com",
	}).AssertCreated().
		AssertJSONPath("hotel.hotelier_id", hotelierA.ID)

	// Admin onboards a hotel for Hotelier B.
	resB1 := client.ActingAs(&admin).PostJSON("/hotels", map[string]any{
		"hotelier_id": hotelierB.ID,
		"name":        "City Center Suites",
		"address":     "99 MG Road",
		"city":        "Bengaluru",
		"country":     "India",
		"phone":       "+91 98200 33333",
		"email":       "citycenter@example.com",
	}).AssertCreated().
		AssertJSONPath("hotel.hotelier_id", hotelierB.ID)

	hotelB1 := resB1.JSON[struct {
		Hotel models.Hotel `json:"hotel"`
	}]().Hotel

	// Admin cannot onboard without a valid hotelier_id (or with an admin ID).
	client.ActingAs(&admin).PostJSON("/hotels", map[string]any{
		"name":    "No Owner Hotel",
		"address": "1 Main St",
		"city":    "Delhi",
		"country": "India",
		"phone":   "+91 98200 44444",
		"email":   "noowner@example.com",
	}).AssertUnprocessable().AssertInvalid("hotelier_id")

	client.ActingAs(&admin).PostJSON("/hotels", map[string]any{
		"hotelier_id": admin.ID,
		"name":        "Admin Owned Hotel",
		"address":     "1 Main St",
		"city":        "Delhi",
		"country":     "India",
		"phone":       "+91 98200 55555",
		"email":       "adminowned@example.com",
	}).AssertUnprocessable().AssertInvalid("hotelier_id")

	// Listing: Admin sees all 3 hotels; Hotelier A sees only 2; Hotelier B sees only 1.
	client.ActingAs(&admin).GetJSON("/hotels").AssertOK().AssertJSONCount("hotels", 3)
	client.ActingAs(&admin).GetJSON("/hotels?hotelier_id="+strconv.FormatInt(hotelierB.ID, 10)).
		AssertOK().AssertJSONCount("hotels", 1)
	client.ActingAs(&hotelierA).GetJSON("/hotels").AssertOK().AssertJSONCount("hotels", 2)
	client.ActingAs(&hotelierB).GetJSON("/hotels").AssertOK().AssertJSONCount("hotels", 1)

	hotelA1Path := "/hotels/" + strconv.FormatInt(hotelA1.ID, 10)
	hotelB1Path := "/hotels/" + strconv.FormatInt(hotelB1.ID, 10)

	// Ownership enforcement: Hotelier B cannot view, update, or delete Hotelier A's hotel (404).
	client.ActingAs(&hotelierB).GetJSON(hotelA1Path).AssertNotFound()
	client.ActingAs(&hotelierB).PatchJSON(hotelA1Path, map[string]any{"name": "Stolen"}).AssertNotFound()
	client.ActingAs(&hotelierB).DeleteJSON(hotelA1Path).AssertNotFound()

	// Admin can view and delete any hotel, but cannot override hotelier profile fields via PATCH (403).
	client.ActingAs(&admin).GetJSON(hotelA1Path).AssertOK().AssertJSONPath("hotel.name", "Sunset Bay Resort")
	client.ActingAs(&admin).PatchJSON(hotelA1Path, map[string]any{"name": "Admin Override"}).AssertForbidden()

	// Owning hotelier updates their own hotel; Admin deletes Hotel B1; Hotelier A deletes Hotel A1.
	client.ActingAs(&hotelierA).PatchJSON(hotelA1Path, map[string]any{
		"name": "Sunset Bay Grand Resort",
	}).AssertOK().AssertJSONPath("hotel.name", "Sunset Bay Grand Resort")

	client.ActingAs(&admin).DeleteJSON(hotelB1Path).AssertNoContent()
	client.AssertModelMissing(&hotelB1)

	client.ActingAs(&hotelierA).DeleteJSON(hotelA1Path).AssertNoContent()
	client.AssertModelMissing(&hotelA1)
}
