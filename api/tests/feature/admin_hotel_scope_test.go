package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestScopedAdminOnlySeesAssignedHotelsBuyoutsAndSales(t *testing.T) {
	client := tests.New(t)
	client.Seed("database")
	ctx := client.Context()

	superAdmin, _ := model.Query[models.User]().WhereEq("email", "superadmin@example.com").First(ctx)
	hotels, err := model.Query[models.Hotel]().OrderBy("id").Get(ctx)
	if err != nil || len(hotels) < 2 {
		t.Fatalf("expected at least 2 seeded hotels, got %d (%v)", len(hotels), err)
	}
	hotelA, hotelB := hotels[0], hotels[1]
	rtA, _ := model.Query[models.RoomType]().WhereEq("hotel_id", hotelA.ID).First(ctx)
	rtB, _ := model.Query[models.RoomType]().WhereEq("hotel_id", hotelB.ID).First(ctx)

	_, _ = db.Exec(ctx, "UPDATE room_types SET booking_mode = 'instant' WHERE id IN (?, ?)", rtA.ID, rtB.ID)

	perms := []string{
		models.PermissionHotelierView, models.PermissionHotelierCreate, models.PermissionHotelierUpdate, models.PermissionHotelierDelete,
		models.PermissionHotelView, models.PermissionHotelCreate, models.PermissionHotelDelete,
		models.PermissionBookingView, models.PermissionBookingApprove, models.PermissionBookingCancel,
		models.PermissionAuditView,
	}

	resA := client.ActingAs(&superAdmin).PostJSON("/admin/admins", map[string]any{
		"name": "Goa Admin", "email": "admin-goa@example.com", "password": "password123",
		"permissions": perms, "hotel_scope": "assigned", "assigned_hotel_ids": []int64{hotelA.ID},
	}).AssertCreated().JSON[struct{ ID int64 `json:"id"` }]()

	resB := client.ActingAs(&superAdmin).PostJSON("/admin/admins", map[string]any{
		"name": "Jaipur Admin", "email": "admin-jaipur@example.com", "password": "password123",
		"permissions": perms, "hotel_scope": "assigned", "assigned_hotel_ids": []int64{hotelB.ID},
	}).AssertCreated().JSON[struct{ ID int64 `json:"id"` }]()

	adminA, _ := model.Find[models.User](ctx, resA.ID)
	adminB, _ := model.Find[models.User](ctx, resB.ID)

	start, end := date.Today(ctx).AddDays(15), date.Today(ctx).AddDays(18)

	// Past-date allotment purchase is rejected with 422
	client.ActingAs(&adminA).PostJSON("/admin/purchases", map[string]any{
		"hotel_id": hotelA.ID, "room_type_id": rtA.ID,
		"start_date": date.Today(ctx).AddDays(-2).String(), "end_date": date.Today(ctx).AddDays(2).String(),
		"rooms_per_night": 2, "net_rate": "5000.00", "b2b_selling_price": "6200.00",
	}).AssertUnprocessable()

	// Admin A can buy Hotel A, blocked (404) on Hotel B
	client.ActingAs(&adminA).PostJSON("/admin/purchases", map[string]any{
		"hotel_id": hotelA.ID, "room_type_id": rtA.ID, "start_date": start.String(), "end_date": end.String(),
		"rooms_per_night": 3, "net_rate": "5000.00", "b2b_selling_price": "6200.00",
	}).AssertCreated()

	client.ActingAs(&adminA).PostJSON("/admin/purchases", map[string]any{
		"hotel_id": hotelB.ID, "room_type_id": rtB.ID, "start_date": start.String(), "end_date": end.String(),
		"rooms_per_night": 2, "net_rate": "7000.00", "b2b_selling_price": "8500.00",
	}).AssertNotFound()

	// Admin B buys Hotel B
	client.ActingAs(&adminB).PostJSON("/admin/purchases", map[string]any{
		"hotel_id": hotelB.ID, "room_type_id": rtB.ID, "start_date": start.String(), "end_date": end.String(),
		"rooms_per_night": 2, "net_rate": "7000.00", "b2b_selling_price": "8500.00",
	}).AssertCreated()

	// Travel Agent books 1 room on Hotel A and 1 room on Hotel B
	token := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": "agent@example.com", "password": "password",
	}).AssertOK().JSON[struct{ Token string `json:"token"` }]().Token

	client.WithHeader("Authorization", "Bearer "+token).PostJSON("/api/v1/bookings", map[string]any{
		"hotel_id": hotelA.ID, "room_type_id": rtA.ID, "check_in": start.String(), "check_out": start.AddDays(1).String(),
		"rooms_count": 1, "guests_count": 2, "guest_name": "Guest A", "guest_email": "ga@example.com", "guest_phone": "+91 90000 00011",
	}).AssertCreated()

	client.WithHeader("Authorization", "Bearer "+token).PostJSON("/api/v1/bookings", map[string]any{
		"hotel_id": hotelB.ID, "room_type_id": rtB.ID, "check_in": start.String(), "check_out": start.AddDays(1).String(),
		"rooms_count": 1, "guests_count": 2, "guest_name": "Guest B", "guest_email": "gb@example.com", "guest_phone": "+91 90000 00022",
	}).AssertCreated()

	// Hotel isolation
	hotelsA := client.ActingAs(&adminA).GetJSON("/hotels").AssertOK().JSON[struct{ Hotels []models.Hotel `json:"hotels"` }]().Hotels
	if len(hotelsA) != 1 || hotelsA[0].ID != hotelA.ID {
		t.Fatalf("Admin A should see ONLY Hotel A, got %d", len(hotelsA))
	}
	client.ActingAs(&adminA).GetJSON("/hotels/" + strconv.FormatInt(hotelB.ID, 10)).AssertNotFound()
	client.ActingAs(&adminA).GetJSON("/admin/hotels/" + strconv.FormatInt(hotelB.ID, 10) + "/supplier").AssertNotFound()

	// Buyout isolation
	poA := client.ActingAs(&adminA).GetJSON("/admin/purchases").AssertOK().JSON[struct{ Purchases []struct{ HotelID int64 `json:"hotel_id"` } `json:"purchases"` }]().Purchases
	for _, p := range poA {
		if p.HotelID != hotelA.ID {
			t.Fatalf("Admin A leaked buyout from hotel %d", p.HotelID)
		}
	}

	// Sales isolation: Admin A only Hotel A, Admin B only Hotel B, SuperAdmin sees BOTH
	salesA := client.ActingAs(&adminA).GetJSON("/admin/bookings").AssertOK().JSON[struct{ Bookings []struct{ HotelName string `json:"hotel_name"` } `json:"bookings"` }]().Bookings
	if len(salesA) == 0 {
		t.Fatalf("Admin A missing Hotel A sales")
	}
	for _, b := range salesA {
		if b.HotelName != hotelA.Name {
			t.Fatalf("Admin A leaked sale from %q", b.HotelName)
		}
	}
	salesB := client.ActingAs(&adminB).GetJSON("/admin/bookings").AssertOK().JSON[struct{ Bookings []struct{ HotelName string `json:"hotel_name"` } `json:"bookings"` }]().Bookings
	if len(salesB) == 0 {
		t.Fatalf("Admin B missing Hotel B sales")
	}
	for _, b := range salesB {
		if b.HotelName != hotelB.Name {
			t.Fatalf("Admin B leaked sale from %q", b.HotelName)
		}
	}
	salesSuper := client.ActingAs(&superAdmin).GetJSON("/admin/bookings").AssertOK().JSON[struct{ Bookings []struct{ HotelName string `json:"hotel_name"` } `json:"bookings"` }]().Bookings
	if len(salesSuper) < len(salesA)+len(salesB) {
		t.Fatalf("SuperAdmin should see overall sales (%d < %d+%d)", len(salesSuper), len(salesA), len(salesB))
	}

	// Hotelier isolation: Admin A creates a new Hotelier -> visible ONLY to Admin A & SuperAdmin, NOT Admin B (404)
	newHotelier := client.ActingAs(&adminA).PostJSON("/admin/hoteliers", map[string]any{
		"name": "Goa Partner Owner", "email": "goa-owner@example.com", "password": "password123",
	}).AssertCreated().JSON[struct{ Hotelier models.User `json:"hotelier"` }]().Hotelier

	hoteliersA := client.ActingAs(&adminA).GetJSON("/admin/hoteliers").AssertOK().JSON[struct{ Hoteliers []models.User `json:"hoteliers"` }]().Hoteliers
	foundInA := false
	for _, h := range hoteliersA {
		if h.ID == newHotelier.ID {
			foundInA = true
		}
	}
	if !foundInA {
		t.Fatalf("Admin A should see hotelier they created")
	}

	hoteliersB := client.ActingAs(&adminB).GetJSON("/admin/hoteliers").AssertOK().JSON[struct{ Hoteliers []models.User `json:"hoteliers"` }]().Hoteliers
	for _, h := range hoteliersB {
		if h.ID == newHotelier.ID {
			t.Fatalf("Admin B leaked hotelier created by Admin A")
		}
	}
	client.ActingAs(&adminB).GetJSON("/admin/hoteliers/" + strconv.FormatInt(newHotelier.ID, 10)).AssertNotFound()

	// New Hotel onboarded by Goa Partner Owner auto-assigns to Admin A ONLY, invisible to Admin B (404)
	newHotel := client.ActingAs(&newHotelier).PostJSON("/hotels", map[string]any{
		"name": "Goa Cliffside Resort", "address": "99 Vagator Rd", "city": "Goa", "country": "India",
		"phone": "+91 98200 77777", "email": "cliffside@example.com",
	}).AssertCreated().JSON[struct{ Hotel models.Hotel `json:"hotel"` }]().Hotel

	client.ActingAs(&adminA).GetJSON("/hotels/" + strconv.FormatInt(newHotel.ID, 10)).AssertOK()
	client.ActingAs(&adminB).GetJSON("/hotels/" + strconv.FormatInt(newHotel.ID, 10)).AssertNotFound()
	client.ActingAs(&superAdmin).GetJSON("/hotels/" + strconv.FormatInt(newHotel.ID, 10)).AssertOK()
}
