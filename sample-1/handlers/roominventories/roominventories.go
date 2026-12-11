package roominventories

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/policies"
)

const maxInventoryRangeDays = 366

var errAllotmentBelowBooked = errors.New("platform allotment below booked allotment")

type InventoryFilters struct {
	From *date.Date `json:"from"`
	To   *date.Date `json:"to"`
}

type UpsertInventory struct {
	StartDate         date.Date       `json:"start_date"`
	EndDate           *date.Date      `json:"end_date"`
	AvailableRooms    int             `json:"available_rooms"`
	PlatformAllotment int             `json:"platform_allotment"`
	Price             numeric.Decimal `json:"price"`
	IsClosed          bool            `json:"is_closed"`
}

func (f *UpsertInventory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartDate, rule.Required),
		rule.Field(&f.AvailableRooms, rule.Min(0)),
		rule.Field(&f.PlatformAllotment, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	hotel, roomType, err := loadHotelAndRoomType(r, policies.ViewHotel)
	if err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[InventoryFilters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.RoomInventory]().
		WhereEq("room_type_id", roomType.ID).
		OrderBy("date")

	if filters.From != nil {
		query = query.WhereGe("date", *filters.From)
	}
	if filters.To != nil {
		query = query.WhereLe("date", *filters.To)
	}

	entries, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"hotel_id":  hotel.ID,
		"room_type": roomType,
		"inventory": entries,
	})
}

func Upsert(r *web.Request) *web.Response {
	hotel, roomType, err := loadHotelAndRoomType(r, policies.UpdateHotel)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpsertInventory]()
	if err != nil {
		return web.Fail(err)
	}

	endDate := form.StartDate
	if form.EndDate != nil {
		endDate = *form.EndDate
	}

	if endDate.Before(form.StartDate) {
		return web.Invalid("end_date", "The end_date must be on or after start_date.")
	}
	if form.StartDate.DaysUntil(endDate)+1 > maxInventoryRangeDays {
		return web.Invalid("end_date", "You can update at most 366 days at a time.")
	}
	if form.AvailableRooms > roomType.TotalRooms {
		return web.Invalid("available_rooms", "Available rooms cannot exceed the room type's total_rooms.")
	}
	if form.PlatformAllotment > form.AvailableRooms {
		return web.Invalid("platform_allotment", "Platform allotment cannot exceed available_rooms.")
	}
	if form.Price.Sign() <= 0 {
		return web.Invalid("price", "The price field must be greater than 0.")
	}
	if form.Price.Scale() > 2 {
		return web.Invalid("price", "The price field must have at most 2 decimal places.")
	}

	prevRows, _ := model.Query[models.RoomInventory]().
		WhereEq("room_type_id", roomType.ID).
		WhereGe("date", form.StartDate).
		WhereLe("date", endDate).
		OrderBy("date").
		Get(r)

	var allotmentErrMsg string
	err = db.Transaction(r, func(ctx context.Context) error {
		for day := form.StartDate; !day.After(endDate); day = day.AddDays(1) {
			booked, err := db.SelectOne[int](ctx,
				"SELECT booked_allotment FROM room_inventories WHERE room_type_id = ? AND date = ? FOR UPDATE",
				roomType.ID, day,
			)
			if err != nil && !db.IsNotFound(err) {
				return err
			}
			if form.PlatformAllotment < booked {
				allotmentErrMsg = "Platform allotment cannot be lower than already booked B2B allotment (" + strconv.Itoa(booked) + " rooms on " + day.String() + ")."
				return errAllotmentBelowBooked
			}

			_, err = db.Exec(ctx, `
				INSERT INTO room_inventories
				(room_type_id, date, available_rooms, platform_allotment, price, b2b_price, is_closed, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ROUND(? * (1 + ? / 100.0), 2), ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
				ON CONFLICT (room_type_id, date) DO UPDATE SET
					available_rooms = EXCLUDED.available_rooms,
					platform_allotment = EXCLUDED.platform_allotment,
					price = EXCLUDED.price,
					b2b_price = CASE
						WHEN room_inventories.price <> EXCLUDED.price OR room_inventories.b2b_price IS NULL
						THEN ROUND(EXCLUDED.price * (1 + ? / 100.0), 2)
						ELSE room_inventories.b2b_price
					END,
					is_closed = EXCLUDED.is_closed,
					updated_at = CURRENT_TIMESTAMP
			`,
				roomType.ID,
				day,
				form.AvailableRooms,
				form.PlatformAllotment,
				form.Price,
				form.Price,
				roomType.B2BMarkupPercent,
				form.IsClosed,
				roomType.B2BMarkupPercent,
			)
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err == errAllotmentBelowBooked {
		return web.Invalid("platform_allotment", allotmentErrMsg)
	}
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(hotel.ID),
		HotelName:  audit.StrPtr(hotel.Name),
		EntityType: "room_inventory",
		EntityID:   audit.Int64Ptr(roomType.ID),
		Action:     "inventory.updated",
		Summary: fmt.Sprintf(
			"Updated daily rate/allotment for \"%s\" (%s → %s): price %s %s, allotment %d, available %d, closed=%v",
			roomType.Name, form.StartDate.String(), endDate.String(), roomType.Currency, form.Price.String(), form.PlatformAllotment, form.AvailableRooms, form.IsClosed,
		),
		OldValues: map[string]any{"previous_days_count": len(prevRows), "sample_previous": prevRows},
		NewValues: map[string]any{
			"room_type": roomType.Name, "start_date": form.StartDate.String(), "end_date": endDate.String(),
			"price": form.Price.String(), "available_rooms": form.AvailableRooms,
			"platform_allotment": form.PlatformAllotment, "is_closed": form.IsClosed,
		},
	})

	entries, err := model.Query[models.RoomInventory]().
		WhereEq("room_type_id", roomType.ID).
		WhereGe("date", form.StartDate).
		WhereLe("date", endDate).
		OrderBy("date").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if wantsJSON(r) {
		return web.JSON(map[string]any{
			"hotel_id":  hotel.ID,
			"room_type": roomType,
			"inventory": entries,
		})
	}

	inertia.Flash(r, "success", "Daily rates and platform allotment updated.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func Destroy(r *web.Request) *web.Response {
	hotel, roomType, err := loadHotelAndRoomType(r, policies.UpdateHotel)
	if err != nil {
		return web.Fail(err)
	}

	entry, err := model.Query[models.RoomInventory]().
		WhereEq("room_type_id", roomType.ID).
		FromRoute(r, "inventory")
	if err != nil {
		return web.Fail(err)
	}

	if entry.BookedAllotment > 0 {
		return web.Invalid("inventory", "Cannot delete a date that has active B2B bookings against platform allotment.")
	}

	if err := model.Delete(r, &entry); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(hotel.ID),
		HotelName:  audit.StrPtr(hotel.Name),
		EntityType: "room_inventory",
		EntityID:   audit.Int64Ptr(entry.ID),
		Action:     "inventory.deleted",
		Summary:    fmt.Sprintf("Deleted daily inventory override for \"%s\" on %s (was %s %s)", roomType.Name, entry.Date.String(), roomType.Currency, entry.Price.String()),
		OldValues:  map[string]any{"date": entry.Date.String(), "price": entry.Price.String(), "platform_allotment": entry.PlatformAllotment},
	})

	if wantsJSON(r) {
		return web.NoContent()
	}

	inertia.Flash(r, "success", "Daily inventory entry deleted.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func wantsJSON(r *web.Request) bool {
	return r.WantsJSON() && r.Header.Get("X-Inertia") == ""
}

func loadHotelAndRoomType(
	r *web.Request,
	policy func(*models.Hotel) auth.Ability[models.User],
) (models.Hotel, models.RoomType, error) {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return models.Hotel{}, models.RoomType{}, err
	}

	if err := auth.Authorize(r, policy(&hotel)); err != nil {
		return models.Hotel{}, models.RoomType{}, err
	}

	roomType, err := model.Query[models.RoomType]().
		WhereEq("hotel_id", hotel.ID).
		FromRoute(r, "room_type")
	if err != nil {
		return models.Hotel{}, models.RoomType{}, err
	}

	return hotel, roomType, nil
}
