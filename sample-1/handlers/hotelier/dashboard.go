package hotelierhandler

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
			"message":     "Hotelier dashboard",
			"user":        user,
			"role":        role,
			"permissions": permissions,
		})
	}

	hotels, err := model.Query[models.Hotel]().
		WhereEq("hotelier_id", user.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	type hotelSummary struct {
		HotelID        int64   `json:"hotel_id" db:"hotel_id"`
		RoomTypes      int64   `json:"room_types" db:"room_types"`
		TotalRooms     int64   `json:"total_rooms" db:"total_rooms"`
		TotalAllotment int64   `json:"total_allotment" db:"total_allotment"`
		MinPrice       *string `json:"min_price" db:"min_price"`
		Currency       *string `json:"currency" db:"currency"`
	}

	summaryRows, err := db.Select[hotelSummary](r, `
		SELECT
			h.id AS hotel_id,
			COUNT(rt.id) AS room_types,
			COALESCE(SUM(rt.total_rooms), 0) AS total_rooms,
			COALESCE(SUM(rt.default_platform_allotment), 0) AS total_allotment,
			MIN(rt.base_price)::text AS min_price,
			MIN(rt.currency) AS currency
		FROM hotels h
		LEFT JOIN room_types rt ON rt.hotel_id = h.id
		WHERE h.hotelier_id = ?
		GROUP BY h.id
	`, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	hotelSummaries := make(map[int64]hotelSummary, len(summaryRows))
	var totalRoomTypes, totalRooms, totalAllotment int64
	for _, s := range summaryRows {
		hotelSummaries[s.HotelID] = s
		totalRoomTypes += s.RoomTypes
		totalRooms += s.TotalRooms
		totalAllotment += s.TotalAllotment
	}

	return inertia.Render("Hotelier/Dashboard", inertia.Props{
		"hotels":         hotels,
		"hotelSummaries": hotelSummaries,
		"stats": map[string]int64{
			"hotels":         int64(len(hotels)),
			"roomTypes":      totalRoomTypes,
			"totalRooms":     totalRooms,
			"totalAllotment": totalAllotment,
		},
	})
}


