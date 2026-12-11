package agentapi

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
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

	if err := model.Update(r, user, db.Values{
		"name": strings.TrimSpace(form.Name),
	}); err != nil {
		return web.Fail(err)
	}

	var agency *models.AgentProfile
	if p, err := model.Query[models.AgentProfile]().WhereEq("user_id", user.ID).First(r); err == nil {
		agencyName := strings.TrimSpace(form.AgencyName)
		if agencyName == "" {
			agencyName = p.AgencyName
		}
		if err := model.Update(r, &p, db.Values{
			"agency_name":   agencyName,
			"contact_phone": trimOpt(form.ContactPhone),
			"city":          trimOpt(form.City),
			"country":       trimOpt(form.Country),
		}); err != nil {
			return web.Fail(err)
		}
		agency = &p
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

	if !hash.Check(form.CurrentPassword, user.Password) {
		return web.Invalid("current_password", "Current password is incorrect.")
	}
	if form.Password != form.PasswordConfirmation {
		return web.Invalid("password_confirmation", "Password confirmation does not match.")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"password": hashed}); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		EntityType: "account",
		EntityID:   audit.Int64Ptr(user.ID),
		Action:     "agent.password_changed",
		Summary:    "Travel Agent changed account password (" + user.Email + ")",
	})

	return web.JSON(map[string]any{
		"message": "Password updated successfully.",
	})
}

func trimOpt(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}
