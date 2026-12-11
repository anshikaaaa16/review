package agentapi

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/confirmations"
	"app/models"
)

type CreateBookingRequest struct {
	HotelID         int64   `json:"hotel_id"`
	RoomTypeID      int64   `json:"room_type_id"`
	CheckIn         string  `json:"check_in"`
	CheckOut        string  `json:"check_out"`
	RoomsCount      int     `json:"rooms_count"`
	GuestsCount     int     `json:"guests_count"`
	GuestName       string  `json:"guest_name"`
	GuestEmail      string  `json:"guest_email"`
	GuestPhone      string  `json:"guest_phone"`
	SpecialRequests *string `json:"special_requests"`
}

func (f *CreateBookingRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.HotelID, rule.Required, rule.Min(1)),
		rule.Field(&f.RoomTypeID, rule.Required, rule.Min(1)),
		rule.Field(&f.CheckIn, rule.Required),
		rule.Field(&f.CheckOut, rule.Required),
		rule.Field(&f.RoomsCount, rule.Required, rule.Min(1), rule.Max(20)),
		rule.Field(&f.GuestsCount, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.GuestName, rule.Required, rule.Max(255)),
		rule.Field(&f.GuestEmail, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.GuestPhone, rule.Required, rule.Max(50)),
	)
}

func CreateBooking(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[CreateBookingRequest]()
	if err != nil {
		return web.Fail(err)
	}
	checkIn, checkOut, nightsCount, dateErr := ParseStayDates(form.CheckIn, form.CheckOut)
	if dateErr != "" {
		return web.Invalid("check_in", dateErr)
	}
	todayDate := date.Of(time.Now().UTC())
	if checkIn.Before(todayDate) {
		return web.Invalid("check_in", "Check-in date cannot be in the past.")
	}

	profile, err := LoadAgentProfile(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if profile != nil && !profile.IsActive {
		return web.Abort(http.StatusForbidden)
	}
	var agentOverride *numeric.Decimal
	if profile != nil {
		agentOverride = profile.MarkupOverridePercent
	}

	hotel, err := model.Query[models.Hotel]().WhereEq("is_active", true).Find(r, form.HotelID)
	if db.IsNotFound(err) {
		return web.Invalid("hotel_id", "Selected hotel is not available for B2B bookings.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if hotel.MinBookingDays > 1 && nightsCount < hotel.MinBookingDays {
		return web.Invalid("check_out", fmt.Sprintf("Minimum stay for this hotel is %d nights.", hotel.MinBookingDays))
	}
	if hotel.BookingCutoffDays > 0 && todayDate.DaysUntil(checkIn) < hotel.BookingCutoffDays {
		return web.Invalid("check_in", fmt.Sprintf("This hotel requires booking at least %d days in advance.", hotel.BookingCutoffDays))
	}

	rt, err := model.Query[models.RoomType]().WhereEq("hotel_id", hotel.ID).WhereEq("is_active", true).Find(r, form.RoomTypeID)
	if db.IsNotFound(err) {
		return web.Invalid("room_type_id", "Selected room type is not active for this hotel.")
	}
	if err != nil {
		return web.Fail(err)
	}
	roomPurchased, err := db.SelectOne[bool](r, `
		SELECT EXISTS (
			SELECT 1 FROM allotment_purchases
			WHERE room_type_id = ? AND status = 'active' AND end_date >= CURRENT_DATE
		)
	`, rt.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !roomPurchased {
		return web.Invalid("room_type_id", "This room category is not available in TripFactory's purchased allotment yet.")
	}
	if form.GuestsCount > rt.MaxOccupancy*form.RoomsCount {
		return web.Invalid("guests_count", fmt.Sprintf("Selected %d room(s) support at most %d guests.", form.RoomsCount, rt.MaxOccupancy*form.RoomsCount))
	}

	bookingID, err := reserveBookingTx(r, user.ID, hotel.ID, rt, form, checkIn, checkOut, nightsCount, agentOverride)
	if err != nil {
		var ve bookingValidationErr
		if errors.As(err, &ve) {
			return web.Invalid(ve.field, ve.msg)
		}
		return web.Fail(err)
	}

	// Immediately dispatch sanitized confirmations to Hotel (net rate only) & Agent (B2B voucher) via TripFactory.
	_ = confirmations.DispatchViaPlatform(r, bookingID)

	views, err := loadAgentBookingViews(r, user.ID, bookingID)
	if err != nil || len(views) == 0 {
		return web.Fail(err)
	}
	nights, err := loadBookingNightViews(r, bookingID)
	if err != nil {
		return web.Fail(err)
	}
	views[0].NightlyBreakdown = nights

	msg := "Booking confirmed against TripFactory B2B allotment."
	if views[0].Status == models.BookingStatusPendingApproval {
		msg = "Booking request submitted — rooms are held pending hotel approval."
	}

	return web.JSON(map[string]any{
		"message": msg,
		"booking": views[0],
	}).WithStatus(http.StatusCreated)
}
