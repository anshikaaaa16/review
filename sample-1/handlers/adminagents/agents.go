package adminagents

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
)

type AgentRow struct {
	ID                    int64            `json:"id" db:"id"`
	Name                  string           `json:"name" db:"name"`
	Email                 string           `json:"email" db:"email"`
	AgencyName            string           `json:"agency_name" db:"agency_name"`
	ContactPhone          *string          `json:"contact_phone" db:"contact_phone"`
	City                  *string          `json:"city" db:"city"`
	Country               *string          `json:"country" db:"country"`
	MarkupOverridePercent *numeric.Decimal `json:"markup_override_percent" db:"markup_override_percent"`
	IsActive              bool             `json:"is_active" db:"is_active"`
	BookingsCount         int64            `json:"bookings_count" db:"bookings_count"`
	ConfirmedSpend        string           `json:"confirmed_spend" db:"confirmed_spend"`
}

func Index(r *web.Request) *web.Response {
	agentRoleID, err := rbac.RoleIDByName(r, models.RoleAgent)
	if err != nil {
		return web.Fail(err)
	}
	agents, err := db.Select[AgentRow](r, `
		SELECT
			u.id, u.name, u.email,
			COALESCE(ap.agency_name, u.name) AS agency_name,
			ap.contact_phone, ap.city, ap.country, ap.markup_override_percent,
			COALESCE(ap.is_active, true) AS is_active,
			COUNT(b.id) AS bookings_count,
			COALESCE(SUM(b.b2b_total) FILTER (WHERE b.status = 'confirmed'), 0)::text AS confirmed_spend
		FROM users u
		LEFT JOIN agent_profiles ap ON ap.user_id = u.id
		LEFT JOIN bookings b ON b.agent_id = u.id
		WHERE u.role_id = ?
		GROUP BY u.id, ap.id
		ORDER BY u.id DESC
	`, agentRoleID)
	if err != nil {
		return web.Fail(err)
	}
	if agents == nil {
		agents = []AgentRow{}
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"agents": agents})
	}
	return inertia.Render("Admin/Agents/Index", inertia.Props{"agents": agents})
}
