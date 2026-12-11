package adminhandler

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
)

func Dashboard(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	role, err := rbac.UserRole(r, user)
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := rbac.UserPermissions(r, user)
	if err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{
			"message":     "Admin dashboard",
			"user":        user,
			"role":        role,
			"permissions": permissions,
		})
	}

	hotelierRoleID, err := rbac.RoleIDByName(r, models.RoleHotelier)
	if err != nil {
		return web.Fail(err)
	}

	restrictedHoteliers, allowedHotelierIDs, err := rbac.AllowedHotelierIDs(r, user)
	if err != nil {
		return web.Fail(err)
	}
	hotelierQuery := model.Query[models.User]().WhereEq("role_id", hotelierRoleID).OrderBy("id")
	if restrictedHoteliers {
		if len(allowedHotelierIDs) == 0 {
			hotelierQuery = hotelierQuery.WhereEq("id", -1)
		} else {
			hotelierQuery = hotelierQuery.WhereIn("id", allowedHotelierIDs)
		}
	}
	hoteliers, err := hotelierQuery.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	restricted, allowedHotelIDs, err := rbac.AdminHotelScope(r, user)
	if err != nil {
		return web.Fail(err)
	}
	hotelScope := rbac.HotelScopeAll
	if restricted {
		hotelScope = rbac.HotelScopeAssigned
	}

	var hotelCount, activeHotelCount, roomTypeCount, auditCount, pendingApprovals int
	var recentHotels []models.Hotel
	var recentAudits []models.AuditLog
	type countRow struct {
		HotelierID int64 `db:"hotelier_id"`
		Total      int64 `db:"total"`
	}
	var countRows []countRow

	if restricted && len(allowedHotelIDs) == 0 {
		recentHotels = []models.Hotel{}
		recentAudits = []models.AuditLog{}
	} else if restricted {
		hotelCount, err = model.Query[models.Hotel]().WhereIn("id", allowedHotelIDs).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		activeHotelCount, err = model.Query[models.Hotel]().WhereIn("id", allowedHotelIDs).WhereEq("is_active", true).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		roomTypeCount, err = model.Query[models.RoomType]().WhereIn("hotel_id", allowedHotelIDs).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		recentHotels, err = model.Query[models.Hotel]().WhereIn("id", allowedHotelIDs).Latest("created_at").Limit(5).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		recentAudits, err = db.Select[models.AuditLog](r, `
			SELECT * FROM audit_logs
			WHERE hotel_id IN (?)
			ORDER BY created_at DESC, id DESC
			LIMIT 10
		`, db.In(allowedHotelIDs))
		if err != nil {
			return web.Fail(err)
		}
		auditCount, err = db.SelectOne[int](r, "SELECT COUNT(*) FROM audit_logs WHERE hotel_id IN (?)", db.In(allowedHotelIDs))
		if err != nil {
			return web.Fail(err)
		}
		pendingApprovals, err = db.SelectOne[int](r, "SELECT COUNT(*) FROM bookings WHERE status = ? AND hotel_id IN (?)", models.BookingStatusPendingApproval, db.In(allowedHotelIDs))
		if err != nil {
			return web.Fail(err)
		}
		countRows, err = db.Select[countRow](r, "SELECT hotelier_id, COUNT(*) AS total FROM hotels WHERE id IN (?) GROUP BY hotelier_id", db.In(allowedHotelIDs))
		if err != nil {
			return web.Fail(err)
		}
	} else {
		hotelCount, err = model.Query[models.Hotel]().Count(r)
		if err != nil {
			return web.Fail(err)
		}
		activeHotelCount, err = model.Query[models.Hotel]().WhereEq("is_active", true).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		roomTypeCount, err = model.Query[models.RoomType]().Count(r)
		if err != nil {
			return web.Fail(err)
		}
		recentHotels, err = model.Query[models.Hotel]().Latest("created_at").Limit(5).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		recentAudits, err = db.Select[models.AuditLog](r, `
			SELECT * FROM audit_logs
			ORDER BY created_at DESC, id DESC
			LIMIT 10
		`)
		if err != nil {
			return web.Fail(err)
		}
		auditCount, err = db.SelectOne[int](r, "SELECT COUNT(*) FROM audit_logs")
		if err != nil {
			return web.Fail(err)
		}
		pendingApprovals, err = db.SelectOne[int](r, "SELECT COUNT(*) FROM bookings WHERE status = ?", models.BookingStatusPendingApproval)
		if err != nil {
			return web.Fail(err)
		}
		countRows, err = db.Select[countRow](r, "SELECT hotelier_id, COUNT(*) AS total FROM hotels GROUP BY hotelier_id")
		if err != nil {
			return web.Fail(err)
		}
	}
	if recentAudits == nil {
		recentAudits = []models.AuditLog{}
	}
	hotelCounts := make(map[int64]int64, len(countRows))
	for _, row := range countRows {
		hotelCounts[row.HotelierID] = row.Total
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"stats": map[string]int{
			"hoteliers":        len(hoteliers),
			"hotels":           hotelCount,
			"activeHotels":     activeHotelCount,
			"roomTypes":        roomTypeCount,
			"auditLogs":        auditCount,
			"pendingApprovals": pendingApprovals,
		},
		"hoteliers":          hoteliers,
		"hotelCounts":        hotelCounts,
		"recentHotels":       recentHotels,
		"recentAudits":       recentAudits,
		"hotelScope":         hotelScope,
		"assignedHotelCount": len(allowedHotelIDs),
	})
}


