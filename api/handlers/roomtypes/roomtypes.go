package roomtypes

import (
	"errors"
	"fmt"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/policies"
	"app/services"
)

func loadHotel(r *web.Request, policy func(*models.Hotel) auth.Ability[models.User]) (*models.Hotel, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("hotel"), 10, 64)
	if err != nil || id <= 0 {
		return nil, web.Abort(404)
	}
	h, err := services.From(r).Hotels.FindHotel(r, id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return nil, web.Abort(404)
		}
		return nil, web.Fail(err)
	}
	if err := auth.Authorize(r, policy(h)); err != nil {
		return nil, web.Fail(err)
	}
	return h, nil
}

func loadRoomType(r *web.Request, hotelID int64) (*models.RoomType, *web.Response) {
	rtID, err := strconv.ParseInt(r.PathValue("room_type"), 10, 64)
	if err != nil || rtID <= 0 {
		return nil, web.Abort(404)
	}
	rt, err := services.From(r).RoomTypes.Find(r, hotelID, rtID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return nil, web.Abort(404)
		}
		return nil, web.Fail(err)
	}
	return rt, nil
}

func Index(r *web.Request) *web.Response {
	hotel, fail := loadHotel(r, policies.ViewHotel)
	if fail != nil {
		return fail
	}
	rts, err := services.From(r).RoomTypes.List(r, hotel.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"room_types": rts})
}

func Show(r *web.Request) *web.Response {
	hotel, fail := loadHotel(r, policies.ViewHotel)
	if fail != nil {
		return fail
	}
	rt, fail := loadRoomType(r, hotel.ID)
	if fail != nil {
		return fail
	}
	return web.JSON(map[string]any{"room_type": rt})
}

func Store(r *web.Request) *web.Response {
	hotel, fail := loadHotel(r, policies.UpdateHotel)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[StoreRoomType]()
	if err != nil {
		return web.Fail(err)
	}
	isActive := true
	if form.IsActive != nil {
		isActive = *form.IsActive
	}
	rt, err := services.From(r).RoomTypes.Create(r, models.RoomType{
		HotelID: hotel.ID, Name: form.Name, Description: form.Description, MaxOccupancy: form.MaxOccupancy,
		TotalRooms: form.TotalRooms, BasePrice: form.BasePrice, Currency: form.Currency,
		DefaultPlatformAllotment: form.DefaultPlatformAllotment, BookingMode: form.BookingMode, IsActive: isActive,
	})
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "room_type", EntityID: audit.Int64Ptr(rt.ID),
		Action:    "room_type.created",
		Summary:   fmt.Sprintf("Added room type \"%s\" (%s %s, allotment %d, mode: %s)", rt.Name, rt.Currency, rt.BasePrice.String(), rt.DefaultPlatformAllotment, rt.BookingMode),
		NewValues: map[string]any{"name": rt.Name, "base_price": rt.BasePrice.String(), "currency": rt.Currency, "total_rooms": rt.TotalRooms, "default_platform_allotment": rt.DefaultPlatformAllotment, "booking_mode": rt.BookingMode},
	})
	if wantsJSON(r) {
		return web.Created(map[string]any{"room_type": rt})
	}
	inertia.Flash(r, "success", "Room type created.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func Update(r *web.Request) *web.Response {
	hotel, fail := loadHotel(r, policies.UpdateHotel)
	if fail != nil {
		return fail
	}
	rt, fail := loadRoomType(r, hotel.ID)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[UpdateRoomType]()
	if err != nil {
		return web.Fail(err)
	}
	var newPrice *numeric.Decimal
	if p, ok := form.BasePrice.Get(); ok {
		newPrice = &p
	}
	var newTotal, newAllot *int
	if v, ok := form.TotalRooms.Get(); ok {
		newTotal = &v
	}
	if v, ok := form.DefaultPlatformAllotment.Get(); ok {
		newAllot = &v
	}
	var newMode *string
	if v, ok := form.BookingMode.Get(); ok {
		newMode = &v
	}
	beforeSnap := map[string]any{
		"name": rt.Name, "base_price": rt.BasePrice.String(), "currency": rt.Currency,
		"total_rooms": rt.TotalRooms, "default_platform_allotment": rt.DefaultPlatformAllotment,
		"booking_mode": rt.BookingMode, "is_active": rt.IsActive,
	}
	if err := services.From(r).RoomTypes.Update(r, rt, map[string]any{
		"name": form.Name, "description": form.Description, "max_occupancy": form.MaxOccupancy,
		"total_rooms": form.TotalRooms, "base_price": form.BasePrice, "currency": form.Currency,
		"default_platform_allotment": form.DefaultPlatformAllotment, "booking_mode": form.BookingMode, "is_active": form.IsActive,
	}, newPrice, newTotal, newAllot, newMode); err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "room_type", EntityID: audit.Int64Ptr(rt.ID),
		Action:    "room_type.updated",
		Summary:   fmt.Sprintf("Updated room type \"%s\" (base price %s %s, allotment %d, mode: %s)", rt.Name, rt.Currency, rt.BasePrice.String(), rt.DefaultPlatformAllotment, rt.BookingMode),
		OldValues: beforeSnap,
		NewValues: map[string]any{
			"name": rt.Name, "base_price": rt.BasePrice.String(), "currency": rt.Currency,
			"total_rooms": rt.TotalRooms, "default_platform_allotment": rt.DefaultPlatformAllotment,
			"booking_mode": rt.BookingMode, "is_active": rt.IsActive,
		},
	})
	if wantsJSON(r) {
		return web.JSON(map[string]any{"room_type": rt})
	}
	inertia.Flash(r, "success", "Room type updated.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func Destroy(r *web.Request) *web.Response {
	hotel, fail := loadHotel(r, policies.UpdateHotel)
	if fail != nil {
		return fail
	}
	rt, fail := loadRoomType(r, hotel.ID)
	if fail != nil {
		return fail
	}
	oldSnap := map[string]any{"name": rt.Name, "base_price": rt.BasePrice.String(), "booking_mode": rt.BookingMode}
	deletedID := rt.ID
	if err := services.From(r).RoomTypes.Delete(r, rt); err != nil {
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "room_type", EntityID: audit.Int64Ptr(deletedID),
		Action: "room_type.deleted", Summary: fmt.Sprintf("Deleted room type \"%s\" from \"%s\"", rt.Name, hotel.Name), OldValues: oldSnap,
	})
	if wantsJSON(r) {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Room type deleted.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func UpdateBookingMode(r *web.Request) *web.Response {
	hotel, fail := loadHotel(r, policies.UpdateHotel)
	if fail != nil {
		return fail
	}
	rt, fail := loadRoomType(r, hotel.ID)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[UpdateBookingModeForm]()
	if err != nil {
		return web.Fail(err)
	}
	oldMode, err := services.From(r).RoomTypes.UpdateBookingMode(r, rt, form.BookingMode)
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "room_type", EntityID: audit.Int64Ptr(rt.ID),
		Action:    "room_type.booking_mode_changed",
		Summary:   fmt.Sprintf("Changed \"%s\" booking mode from %s to %s", rt.Name, oldMode, form.BookingMode),
		OldValues: map[string]any{"booking_mode": oldMode}, NewValues: map[string]any{"booking_mode": form.BookingMode},
	})
	if wantsJSON(r) {
		return web.JSON(map[string]any{"room_type": rt})
	}
	inertia.Flash(r, "success", "Room booking mode updated.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func wantsJSON(r *web.Request) bool { return r.WantsJSON() && r.Header.Get("X-Inertia") == "" }
