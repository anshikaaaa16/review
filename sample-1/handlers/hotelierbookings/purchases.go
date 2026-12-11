package hotelierbookings

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/web"
)

// HotelierPurchaseRow omits TripFactory's B2B selling price;
// hoteliers review only their contracted net rate and total net payout.
type HotelierPurchaseRow struct {
	ID                int64           `json:"id" db:"id"`
	PurchaseReference string          `json:"purchase_reference" db:"purchase_reference"`
	RequestedByName   string          `json:"requested_by_name" db:"requested_by_name"`
	HotelName         string          `json:"hotel_name" db:"hotel_name"`
	RoomTypeName      string          `json:"room_type_name" db:"room_type_name"`
	StartDate         date.Date       `json:"start_date" db:"start_date"`
	EndDate           date.Date       `json:"end_date" db:"end_date"`
	RoomsPerNight     int             `json:"rooms_per_night" db:"rooms_per_night"`
	NetRate           numeric.Decimal `json:"net_rate" db:"net_rate"`
	TotalNetCost      numeric.Decimal `json:"total_net_cost" db:"total_net_cost"`
	Currency          string          `json:"currency" db:"currency"`
	Status            string          `json:"status" db:"status"`
	Notes             *string         `json:"notes" db:"notes"`
	RejectionReason   *string         `json:"rejection_reason" db:"rejection_reason"`
	CreatedAt         time.Time       `json:"created_at" db:"created_at"`
}

func loadHotelierPurchases(r *web.Request, hotelierID int64) ([]HotelierPurchaseRow, error) {
	rows, err := db.Select[HotelierPurchaseRow](r, `
		SELECT
			ap.id, ap.purchase_reference, u.name AS requested_by_name,
			h.name AS hotel_name, rt.name AS room_type_name,
			ap.start_date, ap.end_date, ap.rooms_per_night,
			ap.net_rate, ap.total_net_cost, ap.currency,
			ap.status, ap.notes, ap.rejection_reason, ap.created_at
		FROM allotment_purchases ap
		INNER JOIN users u ON u.id = ap.purchased_by
		INNER JOIN hotels h ON h.id = ap.hotel_id
		INNER JOIN room_types rt ON rt.id = ap.room_type_id
		WHERE h.hotelier_id = ?
		ORDER BY CASE WHEN ap.status = 'pending_approval' THEN 0 ELSE 1 END, ap.created_at DESC, ap.id DESC
	`, hotelierID)
	if rows == nil {
		rows = []HotelierPurchaseRow{}
	}
	return rows, err
}
