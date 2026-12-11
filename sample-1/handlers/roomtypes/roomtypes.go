package roomtypes

import (
	"fmt"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/policies"
)

func Index(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	roomTypes, err := model.Query[models.RoomType]().
		WhereEq("hotel_id", hotel.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"room_types": roomTypes,
	})
}

func Show(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	roomType, err := model.Query[models.RoomType]().
		WhereEq("hotel_id", hotel.ID).
		FromRoute(r, "room_type")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"room_type": roomType,
	})
}

func Store(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreRoomType]()
	if err != nil {
		return web.Fail(err)
	}

	if form.BasePrice.Sign() <= 0 {
		return web.Invalid("base_price", "The base_price field must be greater than 0.")
	}
	if form.BasePrice.Scale() > 2 {
		return web.Invalid("base_price", "The base_price field must have at most 2 decimal places.")
	}
	if form.DefaultPlatformAllotment > form.TotalRooms {
		return web.Invalid("default_platform_allotment", "Platform allotment cannot exceed total_rooms.")
	}

	currency := form.Currency
	if currency == "" {
		currency = "INR"
	}

	isActive := true
	if form.IsActive != nil {
		isActive = *form.IsActive
	}

	bookingMode := form.BookingMode
	if bookingMode == "" {
		bookingMode = models.BookingModeInstant
	}
	if bookingMode != models.BookingModeInstant && bookingMode != models.BookingModeApprovalRequired {
		return web.Invalid("booking_mode", "Booking mode must be 'instant' or 'approval_required'.")
	}

	roomType := models.RoomType{
		HotelID:                  hotel.ID,
		Name:                     form.Name,
		Description:              form.Description,
		MaxOccupancy:             form.MaxOccupancy,
		TotalRooms:               form.TotalRooms,
		BasePrice:                form.BasePrice,
		Currency:                 currency,
		DefaultPlatformAllotment: form.DefaultPlatformAllotment,
		BookingMode:              bookingMode,
		IsActive:                 isActive,
	}
	if err := model.Create(r, &roomType); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "A room type with this name already exists for this hotel.")
		}

		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(hotel.ID),
		HotelName:  audit.StrPtr(hotel.Name),
		EntityType: "room_type",
		EntityID:   audit.Int64Ptr(roomType.ID),
		Action:     "room_type.created",
		Summary:    fmt.Sprintf("Added room type \"%s\" (%s %s, allotment %d, mode: %s)", roomType.Name, roomType.Currency, roomType.BasePrice.String(), roomType.DefaultPlatformAllotment, roomType.BookingMode),
		NewValues:  map[string]any{"name": roomType.Name, "base_price": roomType.BasePrice.String(), "currency": roomType.Currency, "total_rooms": roomType.TotalRooms, "default_platform_allotment": roomType.DefaultPlatformAllotment, "booking_mode": roomType.BookingMode},
	})

	if wantsJSON(r) {
		return web.Created(map[string]any{
			"room_type": roomType,
		})
	}

	inertia.Flash(r, "success", "Room type created.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func Update(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	roomType, err := model.Query[models.RoomType]().
		WhereEq("hotel_id", hotel.ID).
		FromRoute(r, "room_type")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateRoomType]()
	if err != nil {
		return web.Fail(err)
	}

	if price, present := form.BasePrice.Get(); present {
		if price.Sign() <= 0 {
			return web.Invalid("base_price", "The base_price field must be greater than 0.")
		}
		if price.Scale() > 2 {
			return web.Invalid("base_price", "The base_price field must have at most 2 decimal places.")
		}
	}

	effectiveTotal := roomType.TotalRooms
	if v, present := form.TotalRooms.Get(); present {
		effectiveTotal = v
	}

	effectiveAllotment := roomType.DefaultPlatformAllotment
	if v, present := form.DefaultPlatformAllotment.Get(); present {
		effectiveAllotment = v
	}

	if effectiveAllotment > effectiveTotal {
		return web.Invalid("default_platform_allotment", "Platform allotment cannot exceed total_rooms.")
	}

	if bm, present := form.BookingMode.Get(); present {
		if bm != models.BookingModeInstant && bm != models.BookingModeApprovalRequired {
			return web.Invalid("booking_mode", "Booking mode must be 'instant' or 'approval_required'.")
		}
	}

	beforeSnap := map[string]any{
		"name": roomType.Name, "base_price": roomType.BasePrice.String(), "currency": roomType.Currency,
		"total_rooms": roomType.TotalRooms, "default_platform_allotment": roomType.DefaultPlatformAllotment,
		"booking_mode": roomType.BookingMode, "is_active": roomType.IsActive,
	}

	if err := model.Update(r, &roomType, db.Values{
		"name":                       form.Name,
		"description":                form.Description,
		"max_occupancy":              form.MaxOccupancy,
		"total_rooms":                form.TotalRooms,
		"base_price":                 form.BasePrice,
		"currency":                   form.Currency,
		"default_platform_allotment": form.DefaultPlatformAllotment,
		"booking_mode":               form.BookingMode,
		"is_active":                  form.IsActive,
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "A room type with this name already exists for this hotel.")
		}

		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(hotel.ID),
		HotelName:  audit.StrPtr(hotel.Name),
		EntityType: "room_type",
		EntityID:   audit.Int64Ptr(roomType.ID),
		Action:     "room_type.updated",
		Summary:    fmt.Sprintf("Updated room type \"%s\" (base price %s %s, allotment %d, mode: %s)", roomType.Name, roomType.Currency, roomType.BasePrice.String(), roomType.DefaultPlatformAllotment, roomType.BookingMode),
		OldValues:  beforeSnap,
		NewValues: map[string]any{
			"name": roomType.Name, "base_price": roomType.BasePrice.String(), "currency": roomType.Currency,
			"total_rooms": roomType.TotalRooms, "default_platform_allotment": roomType.DefaultPlatformAllotment,
			"booking_mode": roomType.BookingMode, "is_active": roomType.IsActive,
		},
	})

	if wantsJSON(r) {
		return web.JSON(map[string]any{
			"room_type": roomType,
		})
	}

	inertia.Flash(r, "success", "Room type updated.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func Destroy(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	roomType, err := model.Query[models.RoomType]().
		WhereEq("hotel_id", hotel.ID).
		FromRoute(r, "room_type")
	if err != nil {
		return web.Fail(err)
	}

	oldSnap := map[string]any{"name": roomType.Name, "base_price": roomType.BasePrice.String(), "booking_mode": roomType.BookingMode}
	deletedID := roomType.ID
	if err := model.Delete(r, &roomType); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(hotel.ID),
		HotelName:  audit.StrPtr(hotel.Name),
		EntityType: "room_type",
		EntityID:   audit.Int64Ptr(deletedID),
		Action:     "room_type.deleted",
		Summary:    fmt.Sprintf("Deleted room type \"%s\" from \"%s\"", roomType.Name, hotel.Name),
		OldValues:  oldSnap,
	})

	if wantsJSON(r) {
		return web.NoContent()
	}

	inertia.Flash(r, "success", "Room type deleted.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

// UpdateBookingMode lets hotels quickly switch a room type between instant-book and approval-required anytime.
func UpdateBookingMode(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateHotel(&hotel)); err != nil {
		return web.Fail(err)
	}
	roomType, err := model.Query[models.RoomType]().WhereEq("hotel_id", hotel.ID).FromRoute(r, "room_type")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateBookingModeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.BookingMode != models.BookingModeInstant && form.BookingMode != models.BookingModeApprovalRequired {
		return web.Invalid("booking_mode", "Booking mode must be 'instant' or 'approval_required'.")
	}
	oldMode := roomType.BookingMode
	if _, err := db.Exec(r, "UPDATE room_types SET booking_mode = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", form.BookingMode, roomType.ID); err != nil {
		return web.Fail(err)
	}
	roomType.BookingMode = form.BookingMode

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(hotel.ID),
		HotelName:  audit.StrPtr(hotel.Name),
		EntityType: "room_type",
		EntityID:   audit.Int64Ptr(roomType.ID),
		Action:     "room_type.booking_mode_changed",
		Summary:    fmt.Sprintf("Changed \"%s\" booking mode from %s to %s", roomType.Name, oldMode, form.BookingMode),
		OldValues:  map[string]any{"booking_mode": oldMode},
		NewValues:  map[string]any{"booking_mode": form.BookingMode},
	})

	if wantsJSON(r) {
		return web.JSON(map[string]any{"room_type": roomType})
	}
	inertia.Flash(r, "success", "Room booking mode updated.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func wantsJSON(r *web.Request) bool {
	return r.WantsJSON() && r.Header.Get("X-Inertia") == ""
}
