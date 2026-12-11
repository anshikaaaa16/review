package agentapi

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/models"
	"app/rbac"
)

type LoginRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *LoginRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginRequest]()
	if err != nil {
		return web.Fail(err)
	}

	email := strings.TrimSpace(strings.ToLower(form.Email))
	user, err := model.Query[models.User]().WhereEq("email", email).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("email", "Invalid email or password.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if !hash.Check(form.Password, user.Password) {
		return web.Invalid("email", "Invalid email or password.")
	}

	isAgent, err := rbac.HasRole(r, &user, models.RoleAgent)
	if err != nil {
		return web.Fail(err)
	}
	if !isAgent {
		return web.JSON(map[string]any{
			"message": "Only approved Travel Agent accounts can access the B2B Booking Portal API.",
		}).WithStatus(http.StatusForbidden)
	}

	profile, err := LoadAgentProfile(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if profile != nil && !profile.IsActive {
		return web.JSON(map[string]any{
			"message": "Your Travel Agency account is currently suspended. Contact TripFactory Admin.",
		}).WithStatus(http.StatusForbidden)
	}

	token, err := apitokens.Issue(r, user.ID, strings.TrimSpace(form.DeviceName))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"token":  token,
		"role":   models.RoleAgent,
		"user":   user,
		"agency": profile,
	})
}

func Logout(r *web.Request) *web.Response {
	if err := apitokens.Revoke(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"message": "Signed out successfully.",
	})
}

func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	profile, err := LoadAgentProfile(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	type bookingStats struct {
		TotalBookings     int64  `json:"total_bookings" db:"total_bookings"`
		ConfirmedBookings int64  `json:"confirmed_bookings" db:"confirmed_bookings"`
		CancelledBookings int64  `json:"cancelled_bookings" db:"cancelled_bookings"`
		TotalRoomsBooked  int64  `json:"total_rooms_booked" db:"total_rooms_booked"`
		ConfirmedSpend    string `json:"confirmed_spend" db:"confirmed_spend"`
	}

	stats, err := db.SelectOne[bookingStats](r, `
		SELECT
			COUNT(*) AS total_bookings,
			COUNT(*) FILTER (WHERE status = 'confirmed') AS confirmed_bookings,
			COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled_bookings,
			COALESCE(SUM(rooms_count) FILTER (WHERE status = 'confirmed'), 0) AS total_rooms_booked,
			COALESCE(SUM(b2b_total) FILTER (WHERE status = 'confirmed'), 0)::text AS confirmed_spend
		FROM bookings
		WHERE agent_id = ?
	`, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"user":   user,
		"role":   models.RoleAgent,
		"agency": profile,
		"stats":  stats,
	})
}
