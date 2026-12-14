package agentapi

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
)

type CancelBookingRequest struct {
	Reason *string `json:"reason"`
}

type (
	AgentBookingNight = repositories.AgentBookingNight
	AgentBookingView  = repositories.AgentBookingView
)

func ListBookings(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	bookings, err := services.From(r).Bookings.ListForAgent(
		r,
		user.ID,
		r.URL.Query().Get("status"),
		r.URL.Query().Get("q"),
	)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"bookings": bookings, "total": len(bookings)})
}

func ShowBooking(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	bookingID, err := strconv.ParseInt(r.PathValue("booking"), 10, 64)
	if err != nil || bookingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	view, err := services.From(r).Bookings.ShowForAgent(r, user.ID, bookingID)
	if err != nil {
		return mapServiceErr(err)
	}
	return web.JSON(map[string]any{"booking": view})
}

func CancelBooking(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	bookingID, err := strconv.ParseInt(r.PathValue("booking"), 10, 64)
	if err != nil || bookingID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	var form CancelBookingRequest
	if r.ContentLength > 0 {
		if bound, err := r.Bind[CancelBookingRequest](); err == nil {
			form = bound
		}
	}

	view, err := services.From(r).Bookings.CancelByAgent(r, user.ID, bookingID, form.Reason)
	if err != nil {
		return mapServiceErr(err)
	}
	return web.JSON(map[string]any{
		"message": "Booking cancelled and allotment released back to TripFactory inventory.",
		"booking": view,
	})
}

func mapServiceErr(err error) *web.Response {
	var ve services.ValidationError
	if errors.As(err, &ve) {
		return web.Invalid(ve.Field, ve.Message)
	}
	if errors.Is(err, services.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, services.ErrForbidden) {
		return web.Abort(http.StatusForbidden)
	}
	return web.Fail(err)
}
