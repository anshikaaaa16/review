package feature_test

import (
	"strconv"
	"testing"

	"app/models"
	"app/tests"
)

func TestDailyRoomInventoryPricingAndAllotment(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelierA := createUserWithRole(t, client, models.RoleHotelier)
	hotelierB := createUserWithRole(t, client, models.RoleHotelier)

	hotel := client.ActingAs(&hotelierA).PostJSON("/hotels", map[string]any{
		"name":    "Royal Orchid Stay",
		"address": "18 Lake Road",
		"city":    "Udaipur",
		"country": "India",
		"phone":   "+91 98200 10004",
		"email":   "royalorchid@example.com",
	}).AssertCreated().JSON[struct {
		Hotel models.Hotel `json:"hotel"`
	}]().Hotel

	roomTypesPath := "/hotels/" + strconv.FormatInt(hotel.ID, 10) + "/room-types"
	roomType := client.ActingAs(&hotelierA).PostJSON(roomTypesPath, map[string]any{
		"name":                       "Lake View Suite",
		"max_occupancy":              3,
		"total_rooms":                20,
		"base_price":                 "6000.00",
		"currency":                   "INR",
		"default_platform_allotment": 10,
	}).AssertCreated().JSON[struct {
		RoomType models.RoomType `json:"room_type"`
	}]().RoomType

	invPath := roomTypesPath + "/" + strconv.FormatInt(roomType.ID, 10) + "/inventory"

	// Validation: available > total_rooms and allotment > available fail.
	client.ActingAs(&hotelierA).PutJSON(invPath, map[string]any{
		"start_date":         "2026-12-20",
		"available_rooms":    25,
		"platform_allotment": 10,
		"price":              "6500.00",
	}).AssertUnprocessable().AssertInvalid("available_rooms")

	client.ActingAs(&hotelierA).PutJSON(invPath, map[string]any{
		"start_date":         "2026-12-20",
		"available_rooms":    8,
		"platform_allotment": 10,
		"price":              "6500.00",
	}).AssertUnprocessable().AssertInvalid("platform_allotment")

	// Admin CANNOT override hotel prices or inventory (403); other hotelier gets 404.
	client.ActingAs(&admin).PutJSON(invPath, map[string]any{
		"start_date":         "2026-12-20",
		"available_rooms":    10,
		"platform_allotment": 5,
		"price":              "1000.00",
	}).AssertForbidden()

	client.ActingAs(&hotelierB).PutJSON(invPath, map[string]any{
		"start_date":         "2026-12-20",
		"available_rooms":    10,
		"platform_allotment": 5,
		"price":              "1000.00",
	}).AssertNotFound()

	// Hotelier sets a 3-day range of inventory, pricing, and platform allotment.
	client.ActingAs(&hotelierA).PutJSON(invPath, map[string]any{
		"start_date":         "2026-12-20",
		"end_date":           "2026-12-22",
		"available_rooms":    15,
		"platform_allotment": 8,
		"price":              "6200.00",
	}).AssertOK().AssertJSONCount("inventory", 3)

	// Hotelier immediately updates price & allotment for 2026-12-21 with no admin approval.
	updatedEntries := client.ActingAs(&hotelierA).PutJSON(invPath, map[string]any{
		"start_date":         "2026-12-21",
		"available_rooms":    12,
		"platform_allotment": 6,
		"price":              "7500.00",
	}).AssertOK().
		AssertJSONCount("inventory", 1).
		AssertJSONPath("inventory.0.price", "7500.00").
		AssertJSONPath("inventory.0.platform_allotment", 6).
		JSON[struct {
			Inventory []models.RoomInventory `json:"inventory"`
		}]().Inventory

	// Admin can inspect inventory & prices (read-only oversight) with date range filter.
	client.ActingAs(&admin).GetJSON(invPath + "?from=2026-12-20&to=2026-12-21").
		AssertOK().
		AssertJSONCount("inventory", 2).
		AssertJSONPath("inventory.1.price", "7500.00")

	// Other hotelier cannot inspect Hotelier A's inventory (404).
	client.ActingAs(&hotelierB).GetJSON(invPath).AssertNotFound()

	// Hotelier deletes one daily entry; remaining 2 stay intact.
	client.ActingAs(&hotelierA).DeleteJSON(invPath + "/" + strconv.FormatInt(updatedEntries[0].ID, 10)).AssertNoContent()
	client.ActingAs(&hotelierA).GetJSON(invPath).AssertOK().AssertJSONCount("inventory", 2)
}
