package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTripFactoryMediatedConfirmationsAndHCNRelay(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac", "taxonomies", "database")

	tok := client.PostJSON("/api/v1/auth/login", map[string]any{"email": "agent@example.com", "password": "password"}).
		AssertOK().JSON[struct {
		Token string `json:"token"`
	}]()
	agent := client.WithToken(tok.Token)

	ci := time.Now().UTC().AddDate(0, 0, 6).Format("2006-01-02")
	co := time.Now().UTC().AddDate(0, 0, 8).Format("2006-01-02")

	search := agent.GetJSON(fmt.Sprintf("/api/v1/hotels?check_in=%s&check_out=%s", ci, co)).AssertOK().JSON[struct {
		Hotels []struct {
			ID int64 `json:"id"`
		} `json:"hotels"`
	}]()
	hotelID := search.Hotels[0].ID
	detail := agent.GetJSON(fmt.Sprintf("/api/v1/hotels/%d?check_in=%s&check_out=%s", hotelID, ci, co)).AssertOK().JSON[struct {
		RoomQuotes []struct {
			RoomTypeID int64 `json:"room_type_id"`
		} `json:"room_quotes"`
	}]()
	rtID := detail.RoomQuotes[0].RoomTypeID

	created := agent.PostJSON("/api/v1/bookings", map[string]any{
		"hotel_id": hotelID, "room_type_id": rtID, "check_in": ci, "check_out": co,
		"rooms_count": 1, "guests_count": 2,
		"guest_name": "Ananya Iyer", "guest_email": "ananya@travel.in", "guest_phone": "+91 98222 11122",
	}).AssertStatus(http.StatusCreated).JSON[struct {
		Booking struct {
			ID       int64  `json:"id"`
			B2BTotal string `json:"b2b_total"`
		} `json:"booking"`
	}]()

	// 1. Verify TripFactory dispatched 2 separate sanitized confirmations (hotel + agent).
	logs, err := db.Select[models.BookingConfirmation](client.Context(),
		"SELECT * FROM booking_confirmations WHERE booking_id = ? ORDER BY id", created.Booking.ID,
	)
	if err != nil || len(logs) != 2 {
		t.Fatalf("expected 2 platform confirmations (hotel + agent), got %d (err=%v)", len(logs), err)
	}
	var hotelLog, agentLog models.BookingConfirmation
	for _, l := range logs {
		if l.SentByPlatform != "TripFactory" {
			t.Fatalf("expected confirmation sent via TripFactory, got %q", l.SentByPlatform)
		}
		if l.RecipientType == "hotel" {
			hotelLog = l
		} else if l.RecipientType == "agent" {
			agentLog = l
		}
	}
	// Hotel confirmation must NEVER leak the travel agent's email or B2B selling price.
	if strings.Contains(hotelLog.PayloadSummary, "agent@example.com") || strings.Contains(hotelLog.PayloadSummary, created.Booking.B2BTotal) {
		t.Fatalf("hotel confirmation leaked agent identity or B2B price: %s", hotelLog.PayloadSummary)
	}
	if !strings.Contains(hotelLog.PayloadSummary, "TripFactory") {
		t.Fatalf("hotel confirmation must state TripFactory as merchant of record: %s", hotelLog.PayloadSummary)
	}
	if !strings.Contains(agentLog.PayloadSummary, created.Booking.B2BTotal) {
		t.Fatalf("agent confirmation missing B2B total: %s", agentLog.PayloadSummary)
	}

	// 2. Hotelier records Hotel Confirmation Number (HCN) -> relayed back to Travel Agent via TripFactory.
	hotel, _ := model.Query[models.Hotel]().Find(client.Context(), hotelID)
	hotelier, _ := model.Query[models.User]().Find(client.Context(), hotel.HotelierID)

	client.ActingAs(&hotelier).PostJSON(fmt.Sprintf("/hotelier/bookings/%d/confirm-hcn", created.Booking.ID), map[string]any{
		"hotel_confirmation_number": "HCN-GOA-77441",
	}).AssertOK().AssertJSONPath("hotel_confirmation_number", "HCN-GOA-77441")

	// Agent immediately sees the HCN on their voucher API response.
	agent.GetJSON(fmt.Sprintf("/api/v1/bookings/%d", created.Booking.ID)).
		AssertOK().
		AssertJSONPath("booking.hotel_confirmation_number", "HCN-GOA-77441")
}
