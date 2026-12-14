package adminagents

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
)

type CreateAgentForm struct {
	Name                  string           `json:"name"`
	Email                 string           `json:"email"`
	Password              string           `json:"password"`
	AgencyName            string           `json:"agency_name"`
	ContactPhone          *string          `json:"contact_phone"`
	City                  *string          `json:"city"`
	Country               *string          `json:"country"`
	MarkupOverridePercent *numeric.Decimal `json:"markup_override_percent"`
}

func (f *CreateAgentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
		rule.Field(&f.AgencyName, rule.Required, rule.Max(255)),
	)
}

type UpdateAgentForm struct {
	AgencyName            string           `json:"agency_name"`
	ContactPhone          *string          `json:"contact_phone"`
	City                  *string          `json:"city"`
	Country               *string          `json:"country"`
	MarkupOverridePercent *numeric.Decimal `json:"markup_override_percent"`
	IsActive              bool             `json:"is_active"`
}

func (f *UpdateAgentForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.AgencyName, rule.Required, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateAgentForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = services.From(r).Agents.Create(r, services.CreateAgentInput{
		Name: form.Name, Email: form.Email, Password: form.Password, AgencyName: form.AgencyName,
		Phone: form.ContactPhone, City: form.City, Country: form.Country, MarkupOverridePercent: form.MarkupOverridePercent,
	})
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]string{"message": "Travel Agent created."}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "success", "Travel Agent onboarded for B2B Portal API access.")
	return web.Redirect("/admin/agents")
}

func Update(r *web.Request) *web.Response {
	agentID, err := strconv.ParseInt(r.PathValue("agent"), 10, 64)
	if err != nil || agentID <= 0 {
		return web.Abort(404)
	}
	form, err := r.Validate[UpdateAgentForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = services.From(r).Agents.Update(r, agentID, services.UpdateAgentInput{
		AgencyName: form.AgencyName, Phone: form.ContactPhone, City: form.City,
		Country: form.Country, MarkupOverridePercent: form.MarkupOverridePercent, IsActive: form.IsActive,
	})
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Travel Agent settings updated.")
	return web.Redirect("/admin/agents")
}

func Destroy(r *web.Request) *web.Response {
	agentID, err := strconv.ParseInt(r.PathValue("agent"), 10, 64)
	if err != nil || agentID <= 0 {
		return web.Abort(404)
	}
	if err := services.From(r).Agents.Delete(r, agentID); err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Travel Agent removed.")
	return web.Redirect("/admin/agents")
}
