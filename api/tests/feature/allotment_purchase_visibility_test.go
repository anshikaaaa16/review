package feature_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestHotelsAppearInAgentPortalOnlyAfterAdminPurchasesAllotment(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac", "taxonomies", "database")

	admin, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatalf("loading admin: %v", err)
	}

	// Royal Heritage Haveli is seeded as unpurchased hotelier supply (3rd hotel in demoSpecs).
	unpurchasedHotel, err := model.Query[models.Hotel]().WhereEq("name", "Royal Haveli Heritage Palace").First(client.Context())
	if err != nil {
		t.Fatalf("loading unpurchased hotel: %v", err)
	}
	rt, err := model.Query[models.RoomType]().WhereEq("hotel_id", unpurchasedHotel.ID).OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatalf("loading room type: %v", err)
	}

	tok := client.PostJSON("/api/v1/auth/login", map[string]any{"email": "agent@example.com", "password": "password"}).
		AssertOK().JSON[struct {
		Token string `json:"token"`
	}]()
	agent := client.WithToken(tok.Token)

	ci := time.Now().UTC().AddDate(0, 0, 5).Format("2006-01-02")
	co := time.Now().UTC().AddDate(0, 0, 7).Format("2006-01-02")

	// 1. Before Admin purchases allotment: hidden from Agent Portal search (not in list), 404 on detail, 422 on booking!
	beforeSearch := agent.GetJSON(fmt.Sprintf("/api/v1/hotels?check_in=%s&check_out=%s", ci, co)).AssertOK().JSON[struct {
		Hotels []struct {
			ID int64 `json:"id"`
		} `json:"hotels"`
	}]()
	for _, h := range beforeSearch.Hotels {
		if h.ID == unpurchasedHotel.ID {
			t.Fatalf("unpurchased hotel %d should NOT appear in Agent Portal before Admin purchases allotment", unpurchasedHotel.ID)
		}
	}
	agent.GetJSON(fmt.Sprintf("/api/v1/hotels/%d?check_in=%s&check_out=%s", unpurchasedHotel.ID, ci, co)).AssertStatus(http.StatusNotFound)
	agent.PostJSON("/api/v1/bookings", map[string]any{
		"hotel_id": unpurchasedHotel.ID, "room_type_id": rt.ID, "check_in": ci, "check_out": co,
		"rooms_count": 1, "guests_count": 2,
		"guest_name": "Blocked Guest", "guest_email": "b@client.com", "guest_phone": "+91 90000 00001",
	}).AssertStatus(http.StatusUnprocessableEntity)

	// 2. Admin purchases 5 rooms/night from Royal Heritage Haveli at net ₹11,200, B2B ₹12,500!
	client.ActingAs(&admin).PostJSON("/admin/purchases", map[string]any{
		"hotel_id":          unpurchasedHotel.ID,
		"room_type_id":      rt.ID,
		"start_date":        ci,
		"end_date":          co,
		"rooms_per_night":   5,
		"net_rate":          "11200.00",
		"b2b_selling_price": "12500.00",
		"notes":             "Jaipur peak season block",
	}).AssertCreated()

	// 3. Immediately visible in Agent Portal search, detail, and bookable at ₹12,500/night!
	afterSearch := agent.GetJSON(fmt.Sprintf("/api/v1/hotels?check_in=%s&check_out=%s", ci, co)).AssertOK().JSON[struct {
		Hotels []struct {
			ID int64 `json:"id"`
		} `json:"hotels"`
	}]()
	found := false
	for _, h := range afterSearch.Hotels {
		if h.ID == unpurchasedHotel.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("purchased hotel %d MUST appear in Agent Portal immediately after Admin buys allotment", unpurchasedHotel.ID)
	}

	detail := agent.GetJSON(fmt.Sprintf("/api/v1/hotels/%d?check_in=%s&check_out=%s", unpurchasedHotel.ID, ci, co)).AssertOK().JSON[struct {
		RoomQuotes []struct {
			RoomTypeID         int64  `json:"room_type_id"`
			RemainingAllotment int    `json:"remaining_allotment"`
			AvgNightlyB2BRate  string `json:"avg_nightly_b2b_rate"`
		} `json:"room_quotes"`
	}]()
	if len(detail.RoomQuotes) == 0 || detail.RoomQuotes[0].RemainingAllotment != 5 || detail.RoomQuotes[0].AvgNightlyB2BRate != "12500.00" {
		t.Fatalf("unexpected purchased room quote: %+v", detail.RoomQuotes)
	}

	// Agent books 2 rooms -> succeeds!
	agent.PostJSON("/api/v1/bookings", map[string]any{
		"hotel_id": unpurchasedHotel.ID, "room_type_id": rt.ID, "check_in": ci, "check_out": co,
		"rooms_count": 2, "guests_count": 2,
		"guest_name": "Happy Client", "guest_email": "happy@client.com", "guest_phone": "+91 90000 00002",
	}).AssertStatus(http.StatusCreated)
}
