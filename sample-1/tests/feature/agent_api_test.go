package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/rbac"
	"app/tests"
)

func seedAgent(t *testing.T, client *laraveltest.Client, email, agency string) {
	t.Helper()
	roleID, err := rbac.RoleIDByName(client.Context(), models.RoleAgent)
	if err != nil {
		t.Fatalf("finding agent role: %v", err)
	}
	pwd, err := hash.Make(client.Context(), "password")
	if err != nil {
		t.Fatalf("hashing password: %v", err)
	}
	u, _, err := model.FirstOrCreate[models.User](
		client.Context(),
		db.Values{"email": email},
		db.Values{"name": agency + " Rep", "password": pwd, "role_id": &roleID},
	)
	if err != nil {
		t.Fatalf("creating agent: %v", err)
	}
	_, err = db.Exec(client.Context(), `
		INSERT INTO agent_profiles (user_id, agency_name, city, country, is_active, created_at, updated_at)
		VALUES (?, ?, 'Delhi', 'India', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id) DO NOTHING
	`, u.ID, agency)
	if err != nil {
		t.Fatalf("creating agent profile: %v", err)
	}
}

func TestAgentAPIFullB2BFlow(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac", "taxonomies", "database")

	// Non-agent cannot log into B2B Agent API.
	client.PostJSON("/api/v1/auth/login", map[string]any{"email": "hotelier@example.com", "password": "password"}).
		AssertStatus(http.StatusForbidden)

	// Seeded agent logs in and receives Bearer token.
	loginBody := client.PostJSON("/api/v1/auth/login", map[string]any{"email": "agent@example.com", "password": "password"}).
		AssertOK().
		JSON[struct {
			Token string `json:"token"`
			Role  string `json:"role"`
		}]()
	if loginBody.Token == "" || loginBody.Role != models.RoleAgent {
		t.Fatalf("unexpected login response: %+v", loginBody)
	}
	agentClient := client.WithToken(loginBody.Token)

	// Unauthenticated API access returns 401.
	client.GetJSON("/api/v1/hotels").AssertStatus(http.StatusUnauthorized)
	agentClient.GetJSON("/api/v1/auth/me").AssertOK()

	ci := time.Now().UTC().AddDate(0, 0, 8).Format("2006-01-02")
	co := time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02")

	searchRes := agentClient.GetJSON(fmt.Sprintf("/api/v1/hotels?check_in=%s&check_out=%s&rooms=2&guests=2", ci, co)).AssertOK()
	agentClient.GetJSON(fmt.Sprintf("/api/v1/hotels?city=Goa&check_in=%s&check_out=%s", ci, co)).AssertOK()
	if strings.Contains(searchRes.Body, "supplier_name") || strings.Contains(searchRes.Body, "net_rate") {
		t.Fatalf("agent API leaked supplier or net rate fields")
	}

	searchBody := searchRes.JSON[struct {
		Hotels []struct{ ID int64 `json:"id"` } `json:"hotels"`
	}]()
	if len(searchBody.Hotels) == 0 {
		t.Fatalf("expected seeded hotels in search response")
	}

	hotelID := searchBody.Hotels[0].ID
	type detailPayload struct {
		RoomQuotes []struct {
			RoomTypeID         int64 `json:"room_type_id"`
			RemainingAllotment int   `json:"remaining_allotment"`
		} `json:"room_quotes"`
	}
	detailBody := agentClient.GetJSON(fmt.Sprintf("/api/v1/hotels/%d?check_in=%s&check_out=%s&rooms=2&guests=2", hotelID, ci, co)).
		AssertOK().JSON[detailPayload]()
	if len(detailBody.RoomQuotes) == 0 {
		t.Fatalf("expected room quotes")
	}
	rtID, initialRem := detailBody.RoomQuotes[0].RoomTypeID, detailBody.RoomQuotes[0].RemainingAllotment

	// Availability calendar endpoint returns full month grid with daily status & B2B rates.
	calRes := agentClient.GetJSON(fmt.Sprintf("/api/v1/hotels/%d/availability-calendar?room_type_id=%d&month=%s", hotelID, rtID, ci[:7])).AssertOK()
	calBody := calRes.JSON[struct {
		Days []struct {
			Date               string `json:"date"`
			Status             string `json:"status"`
			RemainingAllotment int    `json:"remaining_allotment"`
		} `json:"days"`
	}]()
	if len(calBody.Days) < 28 {
		t.Fatalf("expected full month of calendar days, got %d", len(calBody.Days))
	}

	// Book 2 rooms atomically.
	bookBody := agentClient.PostJSON("/api/v1/bookings", map[string]any{
		"hotel_id": hotelID, "room_type_id": rtID, "check_in": ci, "check_out": co,
		"rooms_count": 2, "guests_count": 2,
		"guest_name": "Vikram Singh", "guest_email": "vikram@client.com", "guest_phone": "+91 98111 00001",
	}).AssertStatus(http.StatusCreated).JSON[struct {
		Booking struct{ ID int64 `json:"id"` } `json:"booking"`
	}]()

	// Overbooking beyond remaining allotment fails with 422.
	agentClient.PostJSON("/api/v1/bookings", map[string]any{
		"hotel_id": hotelID, "room_type_id": rtID, "check_in": ci, "check_out": co,
		"rooms_count": initialRem, "guests_count": 2,
		"guest_name": "Overbook", "guest_email": "over@client.com", "guest_phone": "+91 98111 00002",
	}).AssertStatus(http.StatusUnprocessableEntity)

	// Cross-agent booking isolation returns 404.
	seedAgent(t, client, "other-agent@example.com", "Other Agency")
	otherTok := client.PostJSON("/api/v1/auth/login", map[string]any{"email": "other-agent@example.com", "password": "password"}).
		AssertOK().JSON[struct{ Token string `json:"token"` }]()
	otherClient := client.WithToken(otherTok.Token)
	otherClient.GetJSON(fmt.Sprintf("/api/v1/bookings/%d", bookBody.Booking.ID)).AssertStatus(http.StatusNotFound)
	otherClient.PostJSON(fmt.Sprintf("/api/v1/bookings/%d/cancel", bookBody.Booking.ID), map[string]any{}).AssertStatus(http.StatusNotFound)

	// Cancel booking and verify allotment is restored.
	agentClient.PostJSON(fmt.Sprintf("/api/v1/bookings/%d/cancel", bookBody.Booking.ID), map[string]any{"reason": "Rescheduled"}).AssertOK()
	afterBody := agentClient.GetJSON(fmt.Sprintf("/api/v1/hotels/%d?check_in=%s&check_out=%s&rooms=2&guests=2", hotelID, ci, co)).
		AssertOK().JSON[detailPayload]()
	if afterBody.RoomQuotes[0].RemainingAllotment != initialRem {
		t.Fatalf("expected allotment restored to %d, got %d", initialRem, afterBody.RoomQuotes[0].RemainingAllotment)
	}

	// Logout revokes token.
	agentClient.PostJSON("/api/v1/auth/logout", map[string]any{}).AssertOK()
	agentClient.GetJSON("/api/v1/auth/me").AssertStatus(http.StatusUnauthorized)
}
