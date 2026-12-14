package agentapi

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/services"
)

type UpdateAccountForm struct {
	Name         string  `json:"name"`
	AgencyName   string  `json:"agency_name"`
	ContactPhone *string `json:"contact_phone"`
	City         *string `json:"city"`
	Country      *string `json:"country"`
}

func (f *UpdateAccountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(255)),
		rule.Field(&f.AgencyName, rule.Max(255)),
	)
}

type ChangeAgentPasswordForm struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *ChangeAgentPasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(128)),
		rule.Field(&f.PasswordConfirmation, rule.Required),
	)
}

func UpdateProfile(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}
	form, err := r.Validate[UpdateAccountForm]()
	if err != nil {
		return web.Fail(err)
	}
	agency, err := services.From(r).Auth.UpdateAgentAccount(r, user, form.Name, form.AgencyName, form.ContactPhone, form.City, form.Country)
	if err != nil {
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "account",
		EntityID:   audit.Int64Ptr(user.ID),
		Action:     "agent.profile_updated",
		Summary:    "Travel Agent updated account profile (" + user.Email + ")",
	})
	return web.JSON(map[string]any{
		"message": "Account profile updated successfully.",
		"user":    user,
		"agency":  agency,
	})
}

func UpdatePassword(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}
	form, err := r.Validate[ChangeAgentPasswordForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Auth.ChangePassword(r, user, form.CurrentPassword, form.Password, form.PasswordConfirmation); err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "account",
		EntityID:   audit.Int64Ptr(user.ID),
		Action:     "agent.password_changed",
		Summary:    "Travel Agent changed account password (" + user.Email + ")",
	})
	return web.JSON(map[string]any{"message": "Password updated successfully."})
}

