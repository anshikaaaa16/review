package agentapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func AvailabilityCalendar(r *web.Request) *web.Response {
	hotelID, err := strconv.ParseInt(r.PathValue("hotel"), 10, 64)
	if err != nil || hotelID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	reqRTID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("room_type_id")), 10, 64)
	res, err := services.From(r).Catalog.AvailabilityCalendar(
		r,
		models.CurrentUser(r).ID,
		hotelID,
		reqRTID,
		r.URL.Query().Get("month"),
	)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return web.JSON(res)
}

