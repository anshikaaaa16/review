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

func ShowHotel(r *web.Request) *web.Response {
	hotelID, err := strconv.ParseInt(r.PathValue("hotel"), 10, 64)
	if err != nil || hotelID <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	res, err := services.From(r).Catalog.ShowHotel(
		r,
		models.CurrentUser(r).ID,
		hotelID,
		strings.TrimSpace(r.URL.Query().Get("check_in")),
		strings.TrimSpace(r.URL.Query().Get("check_out")),
		parsePositiveInt(r.URL.Query().Get("rooms"), 1),
		parsePositiveInt(r.URL.Query().Get("guests"), 2),
	)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	return web.JSON(res)
}

