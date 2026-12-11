package adminagents

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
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
	email := strings.TrimSpace(strings.ToLower(form.Email))
	exists, err := db.SelectOne[bool](r, "SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = ?)", email)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("email", "An account with this email already exists.")
	}
	agentRoleID, err := rbac.RoleIDByName(r, models.RoleAgent)
	if err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		uid, err := db.SelectOne[int64](ctx, `
			INSERT INTO users (name, email, password, role_id, created_at, updated_at)
			VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id
		`, strings.TrimSpace(form.Name), email, hashed, agentRoleID)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `
			INSERT INTO agent_profiles (user_id, agency_name, contact_phone, city, country, markup_override_percent, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		`, uid, strings.TrimSpace(form.AgencyName), trimPtr(form.ContactPhone), trimPtr(form.City), trimPtr(form.Country), form.MarkupOverridePercent)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]string{"message": "Travel Agent created."}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "success", "Travel Agent onboarded for B2B Portal API access.")
	return web.Redirect("/admin/agents")
}

func Update(r *web.Request) *web.Response {
	agentRoleID, err := rbac.RoleIDByName(r, models.RoleAgent)
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().WhereEq("role_id", agentRoleID).FromRoute(r, "agent")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateAgentForm]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = db.Exec(r, `
		INSERT INTO agent_profiles (user_id, agency_name, contact_phone, city, country, markup_override_percent, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id) DO UPDATE SET
			agency_name = EXCLUDED.agency_name,
			contact_phone = EXCLUDED.contact_phone,
			city = EXCLUDED.city,
			country = EXCLUDED.country,
			markup_override_percent = EXCLUDED.markup_override_percent,
			is_active = EXCLUDED.is_active,
			updated_at = CURRENT_TIMESTAMP
	`, user.ID, strings.TrimSpace(form.AgencyName), trimPtr(form.ContactPhone), trimPtr(form.City), trimPtr(form.Country), form.MarkupOverridePercent, form.IsActive)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Travel Agent settings updated.")
	return web.Redirect("/admin/agents")
}

func Destroy(r *web.Request) *web.Response {
	agentRoleID, err := rbac.RoleIDByName(r, models.RoleAgent)
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().WhereEq("role_id", agentRoleID).FromRoute(r, "agent")
	if err != nil {
		return web.Fail(err)
	}
	cnt, err := db.SelectOne[int64](r, "SELECT COUNT(*) FROM bookings WHERE agent_id = ?", user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if cnt > 0 {
		return web.Invalid("agent", "Cannot delete a travel agent with existing bookings. Suspend the account instead.")
	}
	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Travel Agent removed.")
	return web.Redirect("/admin/agents")
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}
