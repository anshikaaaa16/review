package adminpurchases

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

func purchaseBlockTx(r *web.Request, userID, hotelID int64, rt models.RoomType, form CreatePurchaseForm, ref string, totalCost numeric.Decimal, notes *string, needsApproval bool) (int64, error) {
	return db.TransactionValue(r, func(ctx context.Context) (int64, error) {
		if needsApproval {
			// Wait for Hotelier approval before allocating into room_inventories or publishing to Agent Portal.
			return db.SelectOne[int64](ctx, `
				INSERT INTO allotment_purchases (
					purchase_reference, purchased_by, hotel_id, room_type_id,
					start_date, end_date, rooms_per_night, net_rate, b2b_selling_price,
					total_net_cost, currency, status, notes, created_at, updated_at
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
				RETURNING id
			`, ref, userID, hotelID, rt.ID, form.StartDate, form.EndDate, form.RoomsPerNight,
				form.NetRate.Round(2), form.B2BSellingPrice.Round(2), totalCost, rt.Currency, models.PurchaseStatusPendingApproval, notes)
		}

		for day := form.StartDate; !day.After(form.EndDate); day = day.AddDays(1) {
			existing, err := db.SelectOne[models.RoomInventory](ctx,
				"SELECT * FROM room_inventories WHERE room_type_id = ? AND date = ? FOR UPDATE",
				rt.ID, day,
			)
			if err != nil && !db.IsNotFound(err) {
				return 0, err
			}
			if err == nil {
				newAllot := existing.PlatformAllotment + form.RoomsPerNight
				avail := max(existing.AvailableRooms, rt.TotalRooms)
				if newAllot > avail {
					return 0, purchaseValErr{"rooms_per_night", fmt.Sprintf("On %s, only %d unpurchased rooms remain.", day.String(), max(avail-existing.PlatformAllotment, 0))}
				}
				if _, err := db.Exec(ctx, `
					UPDATE room_inventories SET available_rooms = ?, platform_allotment = ?, price = ?, b2b_price = ?, is_closed = false, updated_at = CURRENT_TIMESTAMP WHERE id = ?
				`, avail, newAllot, form.NetRate.Round(2), form.B2BSellingPrice.Round(2), existing.ID); err != nil {
					return 0, err
				}
			} else {
				if _, err := db.Exec(ctx, `
					INSERT INTO room_inventories (room_type_id, date, available_rooms, platform_allotment, booked_allotment, price, b2b_price, is_closed, created_at, updated_at)
					VALUES (?, ?, ?, ?, 0, ?, ?, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
				`, rt.ID, day, rt.TotalRooms, form.RoomsPerNight, form.NetRate.Round(2), form.B2BSellingPrice.Round(2)); err != nil {
					return 0, err
				}
			}
		}
		return db.SelectOne[int64](ctx, `
			INSERT INTO allotment_purchases (
				purchase_reference, purchased_by, hotel_id, room_type_id,
				start_date, end_date, rooms_per_night, net_rate, b2b_selling_price,
				total_net_cost, currency, status, notes, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id
		`, ref, userID, hotelID, rt.ID, form.StartDate, form.EndDate, form.RoomsPerNight,
			form.NetRate.Round(2), form.B2BSellingPrice.Round(2), totalCost, rt.Currency, models.PurchaseStatusActive, notes)
	})
}
