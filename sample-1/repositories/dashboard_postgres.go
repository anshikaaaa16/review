package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type HotelierCountRow struct {
	HotelierID int64 `db:"hotelier_id"`
	Total      int64 `db:"total"`
}

type HotelierHotelSummary struct {
	HotelID        int64   `json:"hotel_id" db:"hotel_id"`
	RoomTypes      int64   `json:"room_types" db:"room_types"`
	TotalRooms     int64   `json:"total_rooms" db:"total_rooms"`
	TotalAllotment int64   `json:"total_allotment" db:"total_allotment"`
	MinPrice       *string `json:"min_price" db:"min_price"`
	Currency       *string `json:"currency" db:"currency"`
}

type AdminDashboardMetrics struct {
	HotelCount       int
	ActiveHotelCount int
	RoomTypeCount    int
	AuditCount       int
	PendingApprovals int
	RecentHotels     []models.Hotel
	RecentAudits     []models.AuditLog
	CountRows        []HotelierCountRow
}

type DashboardRepository interface {
	ListHoteliersByScope(ctx context.Context, hotelierRoleID int64, restricted bool, allowedIDs []int64) ([]models.User, error)
	LoadAdminMetrics(ctx context.Context, restricted bool, allowedHotelIDs []int64) (AdminDashboardMetrics, error)
	ListHotelierHotels(ctx context.Context, hotelierID int64) ([]models.Hotel, error)
	ListHotelierSummaries(ctx context.Context, hotelierID int64) ([]HotelierHotelSummary, error)
	ListAuditLogs(ctx context.Context, restricted bool, allowedHotelIDs []int64) ([]models.AuditLog, error)
	ListHotelsByScope(ctx context.Context, restricted bool, allowedHotelIDs []int64) ([]models.Hotel, error)
}

type PostgresDashboardRepo struct{}

func (PostgresDashboardRepo) ListHoteliersByScope(ctx context.Context, roleID int64, restricted bool, allowedIDs []int64) ([]models.User, error) {
	q := model.Query[models.User]().WhereEq("role_id", roleID).OrderBy("id")
	if restricted {
		if len(allowedIDs) == 0 {
			q = q.WhereEq("id", -1)
		} else {
			q = q.WhereIn("id", allowedIDs)
		}
	}
	return q.Get(ctx)
}

func (PostgresDashboardRepo) LoadAdminMetrics(ctx context.Context, restricted bool, ids []int64) (AdminDashboardMetrics, error) {
	var m AdminDashboardMetrics
	var err error
	if restricted && len(ids) == 0 {
		m.RecentHotels, m.RecentAudits = []models.Hotel{}, []models.AuditLog{}
		return m, nil
	}
	hq := model.Query[models.Hotel]()
	aq := model.Query[models.Hotel]().WhereEq("is_active", true)
	rq := model.Query[models.RoomType]()
	lq := model.Query[models.Hotel]().Latest("created_at").Limit(5)
	if restricted {
		hq, aq, rq, lq = hq.WhereIn("id", ids), aq.WhereIn("id", ids), rq.WhereIn("hotel_id", ids), lq.WhereIn("id", ids)
	}
	if m.HotelCount, err = hq.Count(ctx); err != nil {
		return m, err
	}
	if m.ActiveHotelCount, err = aq.Count(ctx); err != nil {
		return m, err
	}
	if m.RoomTypeCount, err = rq.Count(ctx); err != nil {
		return m, err
	}
	if m.RecentHotels, err = lq.Get(ctx); err != nil {
		return m, err
	}
	if restricted {
		m.RecentAudits, err = db.Select[models.AuditLog](ctx, "SELECT * FROM audit_logs WHERE hotel_id IN (?) ORDER BY created_at DESC, id DESC LIMIT 10", db.In(ids))
		if err == nil {
			m.AuditCount, err = db.SelectOne[int](ctx, "SELECT COUNT(*) FROM audit_logs WHERE hotel_id IN (?)", db.In(ids))
		}
		if err == nil {
			m.PendingApprovals, err = db.SelectOne[int](ctx, "SELECT COUNT(*) FROM bookings WHERE status = ? AND hotel_id IN (?)", models.BookingStatusPendingApproval, db.In(ids))
		}
		if err == nil {
			m.CountRows, err = db.Select[HotelierCountRow](ctx, "SELECT hotelier_id, COUNT(*) AS total FROM hotels WHERE id IN (?) GROUP BY hotelier_id", db.In(ids))
		}
	} else {
		m.RecentAudits, err = db.Select[models.AuditLog](ctx, "SELECT * FROM audit_logs ORDER BY created_at DESC, id DESC LIMIT 10")
		if err == nil {
			m.AuditCount, err = db.SelectOne[int](ctx, "SELECT COUNT(*) FROM audit_logs")
		}
		if err == nil {
			m.PendingApprovals, err = db.SelectOne[int](ctx, "SELECT COUNT(*) FROM bookings WHERE status = ?", models.BookingStatusPendingApproval)
		}
		if err == nil {
			m.CountRows, err = db.Select[HotelierCountRow](ctx, "SELECT hotelier_id, COUNT(*) AS total FROM hotels GROUP BY hotelier_id")
		}
	}
	if m.RecentAudits == nil {
		m.RecentAudits = []models.AuditLog{}
	}
	return m, err
}

func (PostgresDashboardRepo) ListHotelierHotels(ctx context.Context, hotelierID int64) ([]models.Hotel, error) {
	return model.Query[models.Hotel]().WhereEq("hotelier_id", hotelierID).OrderBy("id").Get(ctx)
}

func (PostgresDashboardRepo) ListHotelierSummaries(ctx context.Context, hotelierID int64) ([]HotelierHotelSummary, error) {
	return db.Select[HotelierHotelSummary](ctx, `
		SELECT h.id AS hotel_id, COUNT(rt.id) AS room_types, COALESCE(SUM(rt.total_rooms), 0) AS total_rooms,
			COALESCE(SUM(rt.default_platform_allotment), 0) AS total_allotment,
			MIN(rt.base_price)::text AS min_price, MIN(rt.currency) AS currency
		FROM hotels h LEFT JOIN room_types rt ON rt.hotel_id = h.id WHERE h.hotelier_id = ? GROUP BY h.id
	`, hotelierID)
}

func (PostgresDashboardRepo) ListAuditLogs(ctx context.Context, restricted bool, ids []int64) ([]models.AuditLog, error) {
	if restricted && len(ids) == 0 {
		return []models.AuditLog{}, nil
	}
	var rows []models.AuditLog
	var err error
	if restricted {
		rows, err = db.Select[models.AuditLog](ctx, "SELECT * FROM audit_logs WHERE hotel_id IN (?) ORDER BY created_at DESC, id DESC LIMIT 250", db.In(ids))
	} else {
		rows, err = db.Select[models.AuditLog](ctx, "SELECT * FROM audit_logs ORDER BY created_at DESC, id DESC LIMIT 250")
	}
	if rows == nil {
		rows = []models.AuditLog{}
	}
	return rows, err
}

func (PostgresDashboardRepo) ListHotelsByScope(ctx context.Context, restricted bool, ids []int64) ([]models.Hotel, error) {
	q := model.Query[models.Hotel]().OrderBy("name")
	if restricted {
		if len(ids) == 0 {
			q = q.WhereEq("id", -1)
		} else {
			q = q.WhereIn("id", ids)
		}
	}
	return q.Get(ctx)
}
