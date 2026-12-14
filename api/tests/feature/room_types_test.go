package feature_test

import (
	"strconv"
	"testing"

	"app/models"
	"app/tests"
)

func TestRoomTypesCRUDPricingAndAccessControl(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelierA := createUserWithRole(t, client, models.RoleHotelier)
	hotelierB := createUserWithRole(t, client, models.RoleHotelier)

	hotel := client.ActingAs(&hotelierA).PostJSON("/hotels", map[string]any{
		"name":    "Azure Marina Hotel",
		"address": "7 Harbor Way",
		"city":    "Mumbai",
		"country": "India",
		"phone":   "+91 98200 10005",
		"email":   "azuremarina@example.com",
	}).AssertCreated().JSON[struct {
		Hotel models.Hotel `json:"hotel"`
	}]().Hotel

	roomTypesPath := "/hotels/" + strconv.FormatInt(hotel.ID, 10) + "/room-types"

	// Allotment > total_rooms and price <= 0 fail validation.
	client.ActingAs(&hotelierA).PostJSON(roomTypesPath, map[string]any{
		"name":                       "Invalid Room",
		"max_occupancy":              2,
		"total_rooms":                5,
		"base_price":                 "150.00",
		"currency":                   "INR",
		"default_platform_allotment": 6,
	}).AssertUnprocessable().AssertInvalid("default_platform_allotment")

	client.ActingAs(&hotelierA).PostJSON(roomTypesPath, map[string]any{
		"name":                       "Zero Price Room",
		"max_occupancy":              2,
		"total_rooms":                5,
		"base_price":                 "0",
		"default_platform_allotment": 2,
	}).AssertUnprocessable().AssertInvalid("base_price")

	// Owning hotelier creates a room type.
	roomType := client.ActingAs(&hotelierA).PostJSON(roomTypesPath, map[string]any{
		"name":                       "Deluxe Sea View",
		"max_occupancy":              2,
		"total_rooms":                20,
		"base_price":                 "4500.00",
		"currency":                   "inr",
		"default_platform_allotment": 10,
	}).AssertCreated().
		AssertJSONPath("room_type.currency", "INR").
		AssertJSONPath("room_type.base_price", "4500.00").
		AssertJSONPath("room_type.default_platform_allotment", 10).
		JSON[struct {
			RoomType models.RoomType `json:"room_type"`
		}]().RoomType

	rtPath := roomTypesPath + "/" + strconv.FormatInt(roomType.ID, 10)

	// Duplicate room type name in same hotel fails validation.
	client.ActingAs(&hotelierA).PostJSON(roomTypesPath, map[string]any{
		"name":          "Deluxe Sea View",
		"max_occupancy": 2,
		"total_rooms":   10,
		"base_price":    "4000.00",
	}).AssertUnprocessable().AssertInvalid("name")

	// Admin has read-only oversight (200) and CANNOT create, update price, or delete (403).
	client.ActingAs(&admin).GetJSON(roomTypesPath).AssertOK().AssertJSONCount("room_types", 1)
	client.ActingAs(&admin).GetJSON(rtPath).AssertOK()
	client.ActingAs(&admin).PostJSON(roomTypesPath, map[string]any{
		"name":          "Admin Room",
		"max_occupancy": 2,
		"total_rooms":   5,
		"base_price":    "1000.00",
	}).AssertForbidden()
	client.ActingAs(&admin).PatchJSON(rtPath, map[string]any{"base_price": "999.00"}).AssertForbidden()
	client.ActingAs(&admin).DeleteJSON(rtPath).AssertForbidden()

	// Another hotelier gets 404 on Hotelier A's room types.
	client.ActingAs(&hotelierB).GetJSON(roomTypesPath).AssertNotFound()
	client.ActingAs(&hotelierB).PatchJSON(rtPath, map[string]any{"base_price": "100.00"}).AssertNotFound()
	client.ActingAs(&hotelierB).DeleteJSON(rtPath).AssertNotFound()

	// Hotelier changes base price & platform allotment immediately without admin approval.
	client.ActingAs(&hotelierA).PatchJSON(rtPath, map[string]any{
		"base_price":                 "5250.50",
		"default_platform_allotment": 12,
	}).AssertOK().
		AssertJSONPath("room_type.base_price", "5250.50").
		AssertJSONPath("room_type.default_platform_allotment", 12)

	// Hotelier deletes own room type.
	client.ActingAs(&hotelierA).DeleteJSON(rtPath).AssertNoContent()
	client.AssertModelMissing(&roomType)
}
