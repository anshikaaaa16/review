package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestAdminMasterDataCRUDAndRBAC(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")
	client.Seed("taxonomies")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelier := createUserWithRole(t, client, models.RoleHotelier)

	// Hotelier cannot access or modify master data (403).
	client.ActingAs(&hotelier).GetJSON("/admin/master-data").AssertForbidden()
	client.ActingAs(&hotelier).PostJSON("/admin/master-data/amenities", map[string]any{"name": "Helipad"}).AssertForbidden()

	// Admin creates, updates, deactivates, and deletes an amenity.
	created := client.ActingAs(&admin).PostJSON("/admin/master-data/amenities", map[string]any{
		"name":        "Rooftop Infinity Pool",
		"description": "Heated rooftop pool",
	}).AssertCreated().
		AssertJSONPath("item.slug", "rooftop-infinity-pool").
		JSON[struct {
			Item models.TaxonomyItem `json:"item"`
		}]().Item

	// Duplicate name fails validation (422).
	client.ActingAs(&admin).PostJSON("/admin/master-data/amenities", map[string]any{
		"name": "Rooftop Infinity Pool",
	}).AssertUnprocessable().AssertInvalid("name")

	itemPath := "/admin/master-data/amenities/" + strconv.FormatInt(created.ID, 10)
	client.ActingAs(&admin).PatchJSON(itemPath, map[string]any{"is_active": false}).
		AssertOK().AssertJSONPath("item.is_active", false)

	client.ActingAs(&admin).DeleteJSON(itemPath).AssertNoContent()
}

func TestHotelBuilderRoleSplitVisibilityAndDuplicateTaxonomies(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")
	client.Seed("taxonomies")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelierA := createUserWithRole(t, client, models.RoleHotelier)
	hotelierB := createUserWithRole(t, client, models.RoleHotelier)

	hotel := client.ActingAs(&hotelierA).PostJSON("/hotels", map[string]any{
		"name":    "Grand Horizon",
		"address": "1 Beachfront Ave",
		"city":    "Goa",
		"country": "India",
		"phone":   "+91 98200 10002",
		"email":   "horizon@example.com",
	}).AssertCreated().JSON[struct {
		Hotel models.Hotel `json:"hotel"`
	}]().Hotel

	hotelPath := "/hotels/" + strconv.FormatInt(hotel.ID, 10)
	curationPath := "/admin/hotels/" + strconv.FormatInt(hotel.ID, 10) + "/curation"
	supplierPath := "/admin/hotels/" + strconv.FormatInt(hotel.ID, 10) + "/supplier"

	hotelTypeID, err := db.SelectOne[int64](client.Context(), "SELECT id FROM hotel_types ORDER BY id LIMIT 1")
	if err != nil {
		t.Fatal(err)
	}
	amenityID, err := db.SelectOne[int64](client.Context(), "SELECT id FROM amenities ORDER BY id LIMIT 1")
	if err != nil {
		t.Fatal(err)
	}
	badgeID, err := db.SelectOne[int64](client.Context(), "SELECT id FROM badges ORDER BY id LIMIT 1")
	if err != nil {
		t.Fatal(err)
	}

	// Hotelier A updates full profile + taxonomies (including duplicate IDs, which must deduplicate cleanly).
	client.ActingAs(&hotelierA).PatchJSON(hotelPath, map[string]any{
		"destination":          "North Goa",
		"locality":             "Calangute",
		"latitude":             "15.5439000",
		"longitude":            "73.7553000",
		"distance_airport":     "38 km",
		"check_in_time":        "14:00",
		"check_out_time":       "11:00",
		"min_booking_days":     2,
		"booking_cutoff_days":  1,
		"website":              "https://grandhorizon.example.com",
		"hotel_type_ids":       []int64{hotelTypeID, hotelTypeID},
		"amenity_ids":          []int64{amenityID, amenityID},
		"nearby_places":        []map[string]any{{"name": "Baga Beach", "distance_text": "1.2 km"}},
	}).AssertOK().
		AssertJSONPath("hotel.destination", "North Goa").
		AssertJSONPath("hotel.min_booking_days", 2).
		AssertJSONCount("hotel_type_ids", 1).
		AssertJSONCount("amenity_ids", 1).
		AssertJSONCount("nearby_places", 1)

	// Hotelier A CANNOT modify is_featured, badge_ids, or view/edit supplier details (403).
	client.ActingAs(&hotelierA).PatchJSON(hotelPath, map[string]any{"is_featured": true}).AssertForbidden()
	client.ActingAs(&hotelierA).PatchJSON(hotelPath, map[string]any{"badge_ids": []int64{badgeID}}).AssertForbidden()
	client.ActingAs(&hotelierA).PatchJSON(curationPath, map[string]any{"is_featured": true}).AssertForbidden()
	client.ActingAs(&hotelierA).GetJSON(supplierPath).AssertForbidden()
	client.ActingAs(&hotelierA).PatchJSON(supplierPath, map[string]any{"supplier_name": "Hack"}).AssertForbidden()

	// Hotelier B cannot edit Hotelier A's hotel (404).
	client.ActingAs(&hotelierB).PatchJSON(hotelPath, map[string]any{"destination": "Stolen"}).AssertNotFound()

	// Admin CAN update is_featured, badges (deduplicated), and supplier details, while blocked (403) on hotelier fields.
	client.ActingAs(&admin).PatchJSON(hotelPath, map[string]any{"destination": "Admin Override"}).AssertForbidden()
	client.ActingAs(&admin).PatchJSON(curationPath, map[string]any{
		"is_featured":         true,
		"badge_ids":           []int64{badgeID, badgeID},
		"supplier_name":       "Horizon Hospitality Pvt Ltd",
		"supplier_email":      "contracts@horizon.com",
		"contract_start_date": "2026-01-01",
		"contract_end_date":   "2027-01-01",
		"internal_notes":      "Net rate agreement 2026",
	}).AssertOK().
		AssertJSONPath("hotel.is_featured", true).
		AssertJSONCount("badge_ids", 1).
		AssertJSONPath("supplier_detail.supplier_name", "Horizon Hospitality Pvt Ltd")

	// Visibility check: Admin sees supplier_detail; Hotelier NEVER receives supplier_detail.
	client.ActingAs(&admin).GetJSON(hotelPath).
		AssertOK().
		AssertJSONPath("supplier_detail.supplier_name", "Horizon Hospitality Pvt Ltd")

	client.ActingAs(&hotelierA).GetJSON(hotelPath).
		AssertOK().
		AssertJSONMissingPath("supplier_detail")

	// Inertia visibility check: Admin gets supplierDetail prop; Hotelier does NOT.
	client.ActingAs(&hotelierA).Get(hotelPath).
		AssertOK().
		AssertInertia("Hotels/Show").
		AssertPropMissing("supplierDetail")
}
