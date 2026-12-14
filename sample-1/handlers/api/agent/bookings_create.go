package agentapi

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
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

	view, err := services.From(r).Bookings.Create(r, services.CreateBookingInput{
		AgentID:         user.ID,
		HotelID:         form.HotelID,
		RoomTypeID:      form.RoomTypeID,
		CheckIn:         form.CheckIn,
		CheckOut:        form.CheckOut,
		RoomsCount:      form.RoomsCount,
		GuestsCount:     form.GuestsCount,
		GuestName:       form.GuestName,
		GuestEmail:      form.GuestEmail,
		GuestPhone:      form.GuestPhone,
		SpecialRequests: form.SpecialRequests,
	})
	if err != nil {
		return mapServiceErr(err)
	}

	msg := "Booking confirmed against TripFactory B2B allotment."
	if view != nil && view.Status == models.BookingStatusPendingApproval {
		msg = "Booking request submitted — rooms are held pending hotel approval."
	}

	return web.JSON(map[string]any{
		"message": msg,
		"booking": view,
	}).WithStatus(http.StatusCreated)
}

