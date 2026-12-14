package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestLiveRateUpdatesAndAgentMarkupApplyToPurchasedDates(t *testing.T) {
	client := tests.New(t)
	client.Seed("database")
	ctx := client.Context()

	admin, _ := model.Query[models.User]().WhereEq("email", "admin@example.com").First(ctx)
	hotelier, _ := model.Query[models.User]().WhereEq("email", "hotelier@example.com").First(ctx)
	agent, _ := model.Query[models.User]().WhereEq("email", "agent@example.com").First(ctx)
	hotel, _ := model.Query[models.Hotel]().WhereEq("hotelier_id", hotelier.ID).OrderBy("id").First(ctx)
	rt, _ := model.Query[models.RoomType]().WhereEq("hotel_id", hotel.ID).OrderBy("id").First(ctx)
	_, _ = db.Exec(ctx, "UPDATE room_types SET booking_mode = 'instant' WHERE id = ?", rt.ID)

	start := date.Today(ctx).AddDays(25)
	end := start.AddDays(2)

	// 1. Admin purchases allotment at net ₹5000, B2B ₹5500
	client.ActingAs(&admin).PostJSON("/admin/purchases", map[string]any{
		"hotel_id": hotel.ID, "room_type_id": rt.ID, "start_date": start.String(), "end_date": end.String(),
		"rooms_per_night": 3, "net_rate": "5000.00", "b2b_selling_price": "5500.00",
	}).AssertCreated()

	token := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": "agent@example.com", "password": "password",
	}).AssertOK().JSON[struct {
		Token string `json:"token"`
	}]().Token

	getLiveRate := func() string {
		res := client.WithHeader("Authorization", "Bearer "+token).GetJSON(
			fmt.Sprintf("/api/v1/hotels/%d?check_in=%s&check_out=%s&rooms=1&guests=2", hotel.ID, start.String(), start.AddDays(1).String()),
		).AssertOK().JSON[struct {
			RoomQuotes []struct {
				RoomTypeID int64  `json:"room_type_id"`
				AvgRate    string `json:"avg_nightly_b2b_rate"`
			} `json:"room_quotes"`
		}]()
		for _, q := range res.RoomQuotes {
			if q.RoomTypeID == rt.ID {
				return q.AvgRate
			}
		}
		t.Fatalf("room type %d not found in quotes", rt.ID)
		return ""
	}

	if got := getLiveRate(); got != "5500.00" {
		t.Fatalf("expected initial live B2B rate 5500.00, got %s", got)
	}

	// 2. Admin updates B2B markup to 20% -> live purchased date updates immediately to ₹6000.00 (5000 * 1.20)
	client.ActingAs(&admin).PatchJSON(fmt.Sprintf("/admin/room-types/%d/markup", rt.ID), map[string]any{
		"b2b_markup_percent": "20.00",
	})
	if got := getLiveRate(); got != "6000.00" {
		t.Fatalf("expected live rate 6000.00 after 20%% B2B markup update, got %s", got)
	}

	// 3. Hotelier updates daily net price on live date to ₹7000 -> live B2B updates to ₹8400.00 (7000 * 1.20)
	client.ActingAs(&hotelier).PutJSON(fmt.Sprintf("/hotels/%d/room-types/%d/inventory", hotel.ID, rt.ID), map[string]any{
		"start_date": start.String(), "end_date": start.String(),
		"available_rooms": rt.TotalRooms, "platform_allotment": 3, "price": "7000.00", "is_closed": false,
	}).AssertOK()
	if got := getLiveRate(); got != "8400.00" {
		t.Fatalf("expected live rate 8400.00 after hotelier price change to 7000, got %s", got)
	}

	// 4. Admin adds 10% Agent Markup on agent@example.com -> agent sees ₹9240.00 (8400 * 1.10) on live dates!
	_, _ = db.Exec(ctx, "UPDATE agent_profiles SET markup_override_percent = 10.00 WHERE user_id = ?", agent.ID)
	if got := getLiveRate(); got != "9240.00" {
		t.Fatalf("expected live rate 9240.00 with +10%% agent markup, got %s", got)
	}
}
