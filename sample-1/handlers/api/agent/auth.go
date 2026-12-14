package agentapi

import (
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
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
	res, msg, err := services.From(r).Auth.LoginAgent(r, form.Email, form.Password, form.DeviceName)
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		if errors.Is(err, services.ErrForbidden) {
			return web.JSON(map[string]any{"message": msg}).WithStatus(http.StatusForbidden)
		}
		return web.Fail(err)
	}
	return web.JSON(res)
}

func Logout(r *web.Request) *web.Response {
	if err := services.From(r).Auth.RevokeAPIToken(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"message": "Signed out successfully."})
}

func Me(r *web.Request) *web.Response {
	res, err := services.From(r).Auth.AgentMe(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(res)
}

