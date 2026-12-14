package roominventories

import (
	"errors"
	"fmt"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/policies"
	"app/services"
)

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

func loadHotelAndRoomType(r *web.Request, policy func(*models.Hotel) auth.Ability[models.User]) (*models.Hotel, *models.RoomType, *web.Response) {
	hotelID, err := strconv.ParseInt(r.PathValue("hotel"), 10, 64)
	if err != nil || hotelID <= 0 {
		return nil, nil, web.Abort(404)
	}
	hotel, err := services.From(r).Hotels.FindHotel(r, hotelID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return nil, nil, web.Abort(404)
		}
		return nil, nil, web.Fail(err)
	}
	if err := auth.Authorize(r, policy(hotel)); err != nil {
		return nil, nil, web.Fail(err)
	}
	rtID, err := strconv.ParseInt(r.PathValue("room_type"), 10, 64)
	if err != nil || rtID <= 0 {
		return nil, nil, web.Abort(404)
	}
	rt, err := services.From(r).RoomTypes.Find(r, hotel.ID, rtID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return nil, nil, web.Abort(404)
		}
		return nil, nil, web.Fail(err)
	}
	return hotel, rt, nil
}

func Index(r *web.Request) *web.Response {
	hotel, rt, fail := loadHotelAndRoomType(r, policies.ViewHotel)
	if fail != nil {
		return fail
	}
	filters, err := r.Query[InventoryFilters]()
	if err != nil {
		return web.Fail(err)
	}
	entries, err := services.From(r).RoomInventories.List(r, rt.ID, filters.From, filters.To)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"hotel_id": hotel.ID, "room_type": rt, "inventory": entries})
}

func Upsert(r *web.Request) *web.Response {
	hotel, rt, fail := loadHotelAndRoomType(r, policies.UpdateHotel)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[UpsertInventory]()
	if err != nil {
		return web.Fail(err)
	}
	prevRows, entries, endDate, err := services.From(r).RoomInventories.Upsert(r, rt, services.UpsertInventoryInput{
		StartDate: form.StartDate, EndDate: form.EndDate, AvailableRooms: form.AvailableRooms,
		PlatformAllotment: form.PlatformAllotment, Price: form.Price, IsClosed: form.IsClosed,
	})
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "room_inventory", EntityID: audit.Int64Ptr(rt.ID),
		Action: "inventory.updated",
		Summary: fmt.Sprintf("Updated daily rate/allotment for \"%s\" (%s to %s): price %s %s, allotment %d, available %d, closed=%v",
			rt.Name, form.StartDate.String(), endDate.String(), rt.Currency, form.Price.String(), form.PlatformAllotment, form.AvailableRooms, form.IsClosed),
		OldValues: map[string]any{"previous_days_count": len(prevRows), "sample_previous": prevRows},
		NewValues: map[string]any{
			"room_type": rt.Name, "start_date": form.StartDate.String(), "end_date": endDate.String(),
			"price": form.Price.String(), "available_rooms": form.AvailableRooms, "platform_allotment": form.PlatformAllotment, "is_closed": form.IsClosed,
		},
	})
	if wantsJSON(r) {
		return web.JSON(map[string]any{"hotel_id": hotel.ID, "room_type": rt, "inventory": entries})
	}
	inertia.Flash(r, "success", "Daily rates and platform allotment updated.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func Destroy(r *web.Request) *web.Response {
	hotel, rt, fail := loadHotelAndRoomType(r, policies.UpdateHotel)
	if fail != nil {
		return fail
	}
	invID, err := strconv.ParseInt(r.PathValue("inventory"), 10, 64)
	if err != nil || invID <= 0 {
		return web.Abort(404)
	}
	entry, err := services.From(r).RoomInventories.Delete(r, rt.ID, invID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "room_inventory", EntityID: audit.Int64Ptr(entry.ID),
		Action:    "inventory.deleted",
		Summary:   fmt.Sprintf("Deleted daily inventory override for \"%s\" on %s (was %s %s)", rt.Name, entry.Date.String(), rt.Currency, entry.Price.String()),
		OldValues: map[string]any{"date": entry.Date.String(), "price": entry.Price.String(), "platform_allotment": entry.PlatformAllotment},
	})
	if wantsJSON(r) {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Daily inventory entry deleted.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func wantsJSON(r *web.Request) bool { return r.WantsJSON() && r.Header.Get("X-Inertia") == "" }
