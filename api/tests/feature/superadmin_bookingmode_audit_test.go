package feature_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestSuperAdminPermissionTogglesBookingModesAndAuditLogs(t *testing.T) {
	client := tests.New(t)
	client.Seed("rbac", "taxonomies", "database")

	superAdmin, err := model.Query[models.User]().WhereEq("email", "superadmin@example.com").First(client.Context())
	if err != nil {
		t.Fatalf("loading superadmin: %v", err)
	}
	regularAdmin, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatalf("loading admin: %v", err)
	}

	// 1. Regular admin cannot access SuperAdmin-only /admin/admins.
	client.ActingAs(&regularAdmin).GetJSON("/admin/admins").AssertForbidden()

	// 2. SuperAdmin creates a new Admin with ONLY hotelier.view enabled.
	created := client.ActingAs(&superAdmin).PostJSON("/admin/admins", map[string]any{
		"name":        "Ops Admin",
		"email":       "ops-admin@example.com",
		"password":    "password123",
		"permissions": []string{"hotelier.view"},
	}).AssertCreated().JSON[struct {
		ID int64 `json:"id"`
	}]()

	opsAdmin, err := model.Query[models.User]().Find(client.Context(), created.ID)
	if err != nil {
		t.Fatalf("finding created admin: %v", err)
	}

	// Ops Admin can view hoteliers (toggled ON), but is forbidden from /admin/agents and /admin/audit-logs (toggled OFF).
	client.ActingAs(&opsAdmin).GetJSON("/admin/hoteliers").AssertOK()
	client.ActingAs(&opsAdmin).GetJSON("/admin/agents").AssertForbidden()
	client.ActingAs(&opsAdmin).GetJSON("/admin/audit-logs").AssertForbidden()

	// SuperAdmin toggles audit.view ON and hotelier.view OFF for Ops Admin -> takes effect immediately!
	client.ActingAs(&superAdmin).PatchJSON(fmt.Sprintf("/admin/admins/%d", opsAdmin.ID), map[string]any{
		"name":        "Ops Admin Updated",
		"email":       "ops-admin@example.com",
		"permissions": []string{"audit.view"},
	}).AssertOK()

	client.ActingAs(&opsAdmin).GetJSON("/admin/hoteliers").AssertForbidden()
	client.ActingAs(&opsAdmin).GetJSON("/admin/audit-logs").AssertOK()

	// 3. Hotelier toggles a room type to approval_required & updates daily price -> both logged in audit_logs.
	hotel, err := model.Query[models.Hotel]().WhereEq("is_active", true).OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatalf("loading hotel: %v", err)
	}
	hotelier, err := model.Query[models.User]().Find(client.Context(), hotel.HotelierID)
	if err != nil {
		t.Fatalf("loading hotelier: %v", err)
	}
	rt, err := model.Query[models.RoomType]().WhereEq("hotel_id", hotel.ID).OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatalf("loading room type: %v", err)
	}

	client.ActingAs(&hotelier).PatchJSON(fmt.Sprintf("/hotels/%d/room-types/%d/booking-mode", hotel.ID, rt.ID), map[string]any{
		"booking_mode": models.BookingModeApprovalRequired,
	}).AssertOK().AssertJSONPath("room_type.booking_mode", models.BookingModeApprovalRequired)

	ci := time.Now().UTC().AddDate(0, 0, 12).Format("2006-01-02")
	co := time.Now().UTC().AddDate(0, 0, 14).Format("2006-01-02")

	client.ActingAs(&hotelier).PutJSON(fmt.Sprintf("/hotels/%d/room-types/%d/inventory", hotel.ID, rt.ID), map[string]any{
		"start_date":         ci,
		"end_date":           co,
		"available_rooms":    rt.TotalRooms,
		"platform_allotment": rt.DefaultPlatformAllotment,
		"price":              "299.50",
		"is_closed":          false,
	}).AssertOK()

	// 4. Admin requests to purchase allotment on this approval_required room -> status is pending_approval!
	poRes := client.ActingAs(&regularAdmin).PostJSON("/admin/purchases", map[string]any{
		"hotel_id":          hotel.ID,
		"room_type_id":      rt.ID,
		"start_date":        ci,
		"end_date":          co,
		"rooms_per_night":   2,
		"net_rate":          "5000.00",
		"b2b_selling_price": "5600.00",
	}).AssertCreated().JSON[struct {
		ID     int64  `json:"id"`
		Status string `json:"status"`
	}]()
	if poRes.Status != models.PurchaseStatusPendingApproval {
		t.Fatalf("expected purchase status pending_approval on approval_required room, got %q", poRes.Status)
	}

	// Hotelier approves the Admin's purchase request -> status becomes active and rooms are published!
	client.ActingAs(&hotelier).PostJSON(fmt.Sprintf("/hotelier/purchases/%d/approve", poRes.ID), map[string]any{}).
		AssertOK().AssertJSONPath("status", models.PurchaseStatusActive)

	// Travel Agent can now book immediately from TripFactory's approved purchased allotment -> confirmed!
	tok := client.PostJSON("/api/v1/auth/login", map[string]any{"email": "agent@example.com", "password": "password"}).
		AssertOK().JSON[struct {
		Token string `json:"token"`
	}]()
	agentClient := client.WithToken(tok.Token)

	agentClient.PostJSON("/api/v1/bookings", map[string]any{
		"hotel_id": hotel.ID, "room_type_id": rt.ID, "check_in": ci, "check_out": co,
		"rooms_count": 1, "guests_count": 2,
		"guest_name": "Approved Block Guest", "guest_email": "req@client.com", "guest_phone": "+91 98000 00001",
	}).AssertStatus(http.StatusCreated).AssertJSONPath("booking.status", models.BookingStatusConfirmed)

	// 5. Verify DB audit_logs captured all actions and Admin/SuperAdmin can inspect them.
	auditCount, err := db.SelectOne[int64](client.Context(),
		"SELECT COUNT(*) FROM audit_logs WHERE action IN ('user.created', 'user.permissions_updated', 'room_type.booking_mode_changed', 'inventory.updated', 'allotment.purchase_requested', 'allotment.purchase_approved')",
	)
	if err != nil || auditCount < 6 {
		t.Fatalf("expected >= 6 audit_logs entries, got %d (err=%v)", auditCount, err)
	}

	client.ActingAs(&regularAdmin).GetJSON("/admin/audit-logs").AssertOK()

	// 4. SuperAdmin creates a second SuperAdmin -> 2nd SuperAdmin can create a new Admin, cannot self-delete
	sa2Res := client.ActingAs(&superAdmin).PostJSON("/admin/admins", map[string]any{
		"name":     "Co-Founder SuperAdmin",
		"email":    "superadmin2@example.com",
		"password": "password123",
		"role":     "superadmin",
	}).AssertCreated().JSON[struct {
		ID   int64  `json:"id"`
		Role string `json:"role"`
	}]()
	if sa2Res.Role != "superadmin" {
		t.Fatalf("expected superadmin role, got %q", sa2Res.Role)
	}
	sa2, err := model.Find[models.User](client.Context(), sa2Res.ID)
	if err != nil {
		t.Fatalf("finding created superadmin: %v", err)
	}

	// Second SuperAdmin can create a regular Admin
	client.ActingAs(&sa2).PostJSON("/admin/admins", map[string]any{
		"name":        "Created By SA2",
		"email":       "by-sa2@example.com",
		"password":    "password123",
		"role":        "admin",
		"permissions": []string{"hotel.view"},
	}).AssertCreated()

	// SuperAdmin cannot delete themselves, CAN offboard another SuperAdmin when >=2 exist,
	// and cannot delete the last remaining SuperAdmin.
	client.ActingAs(&sa2).DeleteJSON(fmt.Sprintf("/admin/users/%d", sa2.ID)).AssertUnprocessable()
	client.ActingAs(&superAdmin).DeleteJSON(fmt.Sprintf("/admin/users/%d", sa2.ID)).AssertNoContent()
	client.ActingAs(&superAdmin).DeleteJSON(fmt.Sprintf("/admin/users/%d", superAdmin.ID)).AssertUnprocessable()
}
