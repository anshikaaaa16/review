package adminbookings

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
)

type AdminBookingRow struct {
	ID               int64           `json:"id" db:"id"`
	BookingReference string          `json:"booking_reference" db:"booking_reference"`
	AgentName        string          `json:"agent_name" db:"agent_name"`
	AgencyName       string          `json:"agency_name" db:"agency_name"`
	HotelName        string          `json:"hotel_name" db:"hotel_name"`
	HotelCity        string          `json:"hotel_city" db:"hotel_city"`
	RoomTypeName     string          `json:"room_type_name" db:"room_type_name"`
	CheckIn          date.Date       `json:"check_in" db:"check_in"`
	CheckOut         date.Date       `json:"check_out" db:"check_out"`
	Nights           int             `json:"nights" db:"nights"`
	RoomsCount       int             `json:"rooms_count" db:"rooms_count"`
	GuestsCount      int             `json:"guests_count" db:"guests_count"`
	GuestName        string          `json:"guest_name" db:"guest_name"`
	Currency         string          `json:"currency" db:"currency"`
	NetTotal         numeric.Decimal `json:"net_total" db:"net_total"`
	B2BTotal         numeric.Decimal `json:"b2b_total" db:"b2b_total"`
	MarginTotal      numeric.Decimal `json:"margin_total" db:"margin_total"`
	Status                  string     `json:"status" db:"status"`
	HotelConfirmationNumber *string    `json:"hotel_confirmation_number" db:"hotel_confirmation_number"`
	ConfirmationSentAt      *time.Time `json:"confirmation_sent_at" db:"confirmation_sent_at"`
	CreatedAt               time.Time  `json:"created_at" db:"created_at"`
}

type RoomMarkupRow struct {
	RoomTypeID               int64           `json:"room_type_id" db:"room_type_id"`
	HotelName                string          `json:"hotel_name" db:"hotel_name"`
	RoomTypeName             string          `json:"room_type_name" db:"room_type_name"`
	BasePrice                numeric.Decimal `json:"base_price" db:"base_price"`
	Currency                 string          `json:"currency" db:"currency"`
	DefaultPlatformAllotment int             `json:"default_platform_allotment" db:"default_platform_allotment"`
	B2BMarkupPercent         numeric.Decimal `json:"b2b_markup_percent" db:"b2b_markup_percent"`
}

func Index(r *web.Request) *web.Response {
	restricted, allowedHotelIDs, err := rbac.AdminHotelScope(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	var bookings []AdminBookingRow
	var roomMarkups []RoomMarkupRow
	var confirmLogs []models.BookingConfirmation

	if restricted && len(allowedHotelIDs) == 0 {
		bookings = []AdminBookingRow{}
		roomMarkups = []RoomMarkupRow{}
		confirmLogs = []models.BookingConfirmation{}
	} else if restricted {
		bookings, err = db.Select[AdminBookingRow](r, `
			SELECT
				b.id, b.booking_reference, u.name AS agent_name,
				COALESCE(ap.agency_name, u.name) AS agency_name,
				h.name AS hotel_name, h.city AS hotel_city, rt.name AS room_type_name,
				b.check_in, b.check_out, b.nights, b.rooms_count, b.guests_count,
				b.guest_name, b.currency, b.net_total, b.b2b_total,
				(b.b2b_total - b.net_total) AS margin_total, b.status, b.hotel_confirmation_number, b.confirmation_sent_at, b.created_at
			FROM bookings b
			INNER JOIN users u ON u.id = b.agent_id
			LEFT JOIN agent_profiles ap ON ap.user_id = u.id
			INNER JOIN hotels h ON h.id = b.hotel_id
			INNER JOIN room_types rt ON rt.id = b.room_type_id
			WHERE b.hotel_id IN (?)
			ORDER BY b.created_at DESC
		`, db.In(allowedHotelIDs))
		if err != nil {
			return web.Fail(err)
		}
		roomMarkups, err = db.Select[RoomMarkupRow](r, `
			SELECT
				rt.id AS room_type_id, h.name AS hotel_name, rt.name AS room_type_name,
				rt.base_price, rt.currency, rt.default_platform_allotment, rt.b2b_markup_percent
			FROM room_types rt
			INNER JOIN hotels h ON h.id = rt.hotel_id
			WHERE rt.hotel_id IN (?)
			ORDER BY h.name, rt.name
		`, db.In(allowedHotelIDs))
		if err != nil {
			return web.Fail(err)
		}
		confirmLogs, err = db.Select[models.BookingConfirmation](r, `
			SELECT bc.* FROM booking_confirmations bc
			INNER JOIN bookings b ON b.id = bc.booking_id
			WHERE b.hotel_id IN (?)
			ORDER BY bc.created_at DESC, bc.id DESC LIMIT 60
		`, db.In(allowedHotelIDs))
		if err != nil {
			return web.Fail(err)
		}
	} else {
		bookings, err = db.Select[AdminBookingRow](r, `
			SELECT
				b.id, b.booking_reference, u.name AS agent_name,
				COALESCE(ap.agency_name, u.name) AS agency_name,
				h.name AS hotel_name, h.city AS hotel_city, rt.name AS room_type_name,
				b.check_in, b.check_out, b.nights, b.rooms_count, b.guests_count,
				b.guest_name, b.currency, b.net_total, b.b2b_total,
				(b.b2b_total - b.net_total) AS margin_total, b.status, b.hotel_confirmation_number, b.confirmation_sent_at, b.created_at
			FROM bookings b
			INNER JOIN users u ON u.id = b.agent_id
			LEFT JOIN agent_profiles ap ON ap.user_id = u.id
			INNER JOIN hotels h ON h.id = b.hotel_id
			INNER JOIN room_types rt ON rt.id = b.room_type_id
			ORDER BY b.created_at DESC
		`)
		if err != nil {
			return web.Fail(err)
		}
		roomMarkups, err = db.Select[RoomMarkupRow](r, `
			SELECT
				rt.id AS room_type_id, h.name AS hotel_name, rt.name AS room_type_name,
				rt.base_price, rt.currency, rt.default_platform_allotment, rt.b2b_markup_percent
			FROM room_types rt
			INNER JOIN hotels h ON h.id = rt.hotel_id
			ORDER BY h.name, rt.name
		`)
		if err != nil {
			return web.Fail(err)
		}
		confirmLogs, err = db.Select[models.BookingConfirmation](r, `
			SELECT * FROM booking_confirmations ORDER BY created_at DESC, id DESC LIMIT 60
		`)
		if err != nil {
			return web.Fail(err)
		}
	}
	if bookings == nil {
		bookings = []AdminBookingRow{}
	}
	if roomMarkups == nil {
		roomMarkups = []RoomMarkupRow{}
	}
	if confirmLogs == nil {
		confirmLogs = []models.BookingConfirmation{}
	}

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"bookings": bookings, "room_markups": roomMarkups, "confirmations": confirmLogs})
	}
	return inertia.Render("Admin/Bookings/Index", inertia.Props{
		"bookings":      bookings,
		"roomMarkups":   roomMarkups,
		"confirmations": confirmLogs,
	})
}
