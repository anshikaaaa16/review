package confirmations

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/audit"
)

type dispatchRow struct {
	BookingID        int64           `db:"booking_id"`
	BookingReference string          `db:"booking_reference"`
	HotelID          int64           `db:"hotel_id"`
	HotelName        string          `db:"hotel_name"`
	HotelEmail       *string         `db:"hotel_email"`
	HotelierEmail    string          `db:"hotelier_email"`
	RoomTypeName     string          `db:"room_type_name"`
	AgentEmail       string          `db:"agent_email"`
	CheckIn          date.Date       `db:"check_in"`
	CheckOut         date.Date       `db:"check_out"`
	Nights           int             `db:"nights"`
	RoomsCount       int             `db:"rooms_count"`
	GuestName        string          `db:"guest_name"`
	GuestPhone       string          `db:"guest_phone"`
	NetTotal         numeric.Decimal `db:"net_total"`
	B2BTotal         numeric.Decimal `db:"b2b_total"`
}

func loadDispatchRow(ctx context.Context, bookingID int64) (dispatchRow, error) {
	return db.SelectOne[dispatchRow](ctx, `
		SELECT
			b.id AS booking_id, b.booking_reference,
			h.id AS hotel_id, h.name AS hotel_name, h.email AS hotel_email,
			hu.email AS hotelier_email, rt.name AS room_type_name, au.email AS agent_email,
			b.check_in, b.check_out, b.nights, b.rooms_count,
			b.guest_name, b.guest_phone, b.net_total, b.b2b_total
		FROM bookings b
		INNER JOIN hotels h ON h.id = b.hotel_id
		INNER JOIN users hu ON hu.id = h.hotelier_id
		INNER JOIN room_types rt ON rt.id = b.room_type_id
		INNER JOIN users au ON au.id = b.agent_id
		WHERE b.id = ?
	`, bookingID)
}

// DispatchViaPlatform sends sanitized Hotel (net-only) and Agent (B2B-only) confirmations strictly via TripFactory.
func DispatchViaPlatform(ctx context.Context, bookingID int64) error {
	row, err := loadDispatchRow(ctx, bookingID)
	if err != nil {
		return err
	}

	hotelTo := row.HotelierEmail
	if row.HotelEmail != nil && *row.HotelEmail != "" {
		hotelTo = *row.HotelEmail
	}

	hotelSubj := fmt.Sprintf("TripFactory Allotment Confirmation %s — %s (%s)", row.BookingReference, row.HotelName, row.CheckIn.String())
	hotelBody := fmt.Sprintf(
		"Issued by TripFactory (Pre-Purchased Allotment) | Ref: %s | Guest: %s (%s) | Room: %s × %d (%s → %s, %dN) | Contracted Net Payable by TripFactory: ₹%s | Front-desk note: Do NOT collect room tariff from guest; bill TripFactory.",
		row.BookingReference, row.GuestName, row.GuestPhone, row.RoomTypeName, row.RoomsCount,
		row.CheckIn.String(), row.CheckOut.String(), row.Nights, row.NetTotal.String(),
	)

	agentSubj := fmt.Sprintf("TripFactory B2B Voucher %s — %s", row.BookingReference, row.HotelName)
	agentBody := fmt.Sprintf(
		"Confirmed via TripFactory | Ref: %s | Hotel: %s | Guest: %s | Room: %s × %d (%s → %s, %dN) | B2B Payable to TripFactory: ₹%s | Prepaid via TripFactory allotment.",
		row.BookingReference, row.HotelName, row.GuestName, row.RoomTypeName, row.RoomsCount,
		row.CheckIn.String(), row.CheckOut.String(), row.Nights, row.B2BTotal.String(),
	)

	if _, err := db.Exec(ctx, `
		INSERT INTO booking_confirmations (booking_id, recipient_type, recipient_email, channel, sent_by_platform, subject, payload_summary, created_at)
		VALUES (?, 'hotel', ?, 'platform', 'TripFactory', ?, ?, CURRENT_TIMESTAMP)
	`, row.BookingID, hotelTo, hotelSubj, hotelBody); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		INSERT INTO booking_confirmations (booking_id, recipient_type, recipient_email, channel, sent_by_platform, subject, payload_summary, created_at)
		VALUES (?, 'agent', ?, 'platform', 'TripFactory', ?, ?, CURRENT_TIMESTAMP)
	`, row.BookingID, row.AgentEmail, agentSubj, agentBody); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "UPDATE bookings SET confirmation_sent_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?", row.BookingID); err != nil {
		return err
	}

	audit.Record(ctx, audit.Entry{
		HotelID: audit.Int64Ptr(row.HotelID), HotelName: audit.StrPtr(row.HotelName),
		EntityType: "booking", EntityID: audit.Int64Ptr(row.BookingID),
		Action:  "booking.confirmations_dispatched",
		Summary: fmt.Sprintf("TripFactory dispatched confirmations for %s to hotel (%s) and agent (%s)", row.BookingReference, hotelTo, row.AgentEmail),
	})
	return nil
}

// RecordHCN stores the Hotel Confirmation Number and relays it to the Travel Agent via TripFactory.
func RecordHCN(ctx context.Context, bookingID int64, hcn string) error {
	row, err := loadDispatchRow(ctx, bookingID)
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `
		UPDATE bookings SET hotel_confirmation_number = ?, hotel_confirmed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?
	`, hcn, bookingID); err != nil {
		return err
	}

	subj := fmt.Sprintf("Hotel Confirmation Number Updated — %s (HCN: %s)", row.BookingReference, hcn)
	body := fmt.Sprintf("Relayed via TripFactory | Ref: %s | Hotel: %s | Front-Desk HCN: %s | Guest: %s (%s → %s)", row.BookingReference, row.HotelName, hcn, row.GuestName, row.CheckIn.String(), row.CheckOut.String())
	_, _ = db.Exec(ctx, `
		INSERT INTO booking_confirmations (booking_id, recipient_type, recipient_email, channel, sent_by_platform, subject, payload_summary, created_at)
		VALUES (?, 'agent', ?, 'platform', 'TripFactory', ?, ?, CURRENT_TIMESTAMP)
	`, row.BookingID, row.AgentEmail, subj, body)

	audit.Record(ctx, audit.Entry{
		HotelID: audit.Int64Ptr(row.HotelID), HotelName: audit.StrPtr(row.HotelName),
		EntityType: "booking", EntityID: audit.Int64Ptr(row.BookingID),
		Action:    "booking.hcn_recorded",
		Summary:   fmt.Sprintf("Recorded Hotel Confirmation Number %s for %s (%s) and relayed to agent via TripFactory", hcn, row.BookingReference, row.HotelName),
		NewValues: map[string]any{"hotel_confirmation_number": hcn},
	})
	return nil
}
