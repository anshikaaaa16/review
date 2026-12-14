package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type AdminAgentRow struct {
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

type AdminAgentRepository interface {
	ListAgents(ctx context.Context, agentRoleID int64) ([]AdminAgentRow, error)
	EmailExists(ctx context.Context, email string) (bool, error)
	CreateAgentUserAndProfile(ctx context.Context, name, email, hashed string, roleID int64, agencyName string, phone, city, country *string, markup *numeric.Decimal) error
	FindAgentUser(ctx context.Context, agentRoleID, userID int64) (*models.User, error)
	UpsertAgentProfile(ctx context.Context, userID int64, agencyName string, phone, city, country *string, markup *numeric.Decimal, active bool) error
	CountAgentBookings(ctx context.Context, userID int64) (int64, error)
	DeleteUser(ctx context.Context, user *models.User) error
}

type PostgresAdminAgentRepo struct{}

func (PostgresAdminAgentRepo) ListAgents(ctx context.Context, agentRoleID int64) ([]AdminAgentRow, error) {
	rows, err := db.Select[AdminAgentRow](ctx, `
		SELECT u.id, u.name, u.email, COALESCE(ap.agency_name, u.name) AS agency_name,
			ap.contact_phone, ap.city, ap.country, ap.markup_override_percent,
			COALESCE(ap.is_active, true) AS is_active, COUNT(b.id) AS bookings_count,
			COALESCE(SUM(b.b2b_total) FILTER (WHERE b.status = 'confirmed'), 0)::text AS confirmed_spend
		FROM users u LEFT JOIN agent_profiles ap ON ap.user_id = u.id LEFT JOIN bookings b ON b.agent_id = u.id
		WHERE u.role_id = ? GROUP BY u.id, ap.id ORDER BY u.id DESC
	`, agentRoleID)
	if rows == nil {
		rows = []AdminAgentRow{}
	}
	return rows, err
}

func (PostgresAdminAgentRepo) EmailExists(ctx context.Context, email string) (bool, error) {
	return db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = ?)", email)
}

func (PostgresAdminAgentRepo) CreateAgentUserAndProfile(ctx context.Context, name, email, hashed string, roleID int64, agencyName string, phone, city, country *string, markup *numeric.Decimal) error {
	uid, err := db.SelectOne[int64](ctx, "INSERT INTO users (name, email, password, role_id, created_at, updated_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) RETURNING id", name, email, hashed, roleID)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, "INSERT INTO agent_profiles (user_id, agency_name, contact_phone, city, country, markup_override_percent, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)", uid, agencyName, phone, city, country, markup)
	return err
}

func (PostgresAdminAgentRepo) FindAgentUser(ctx context.Context, agentRoleID, userID int64) (*models.User, error) {
	u, err := model.Query[models.User]().WhereEq("role_id", agentRoleID).Find(ctx, userID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &u, err
}

func (PostgresAdminAgentRepo) UpsertAgentProfile(ctx context.Context, userID int64, agencyName string, phone, city, country *string, markup *numeric.Decimal, active bool) error {
	_, err := db.Exec(ctx, `
		INSERT INTO agent_profiles (user_id, agency_name, contact_phone, city, country, markup_override_percent, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id) DO UPDATE SET
			agency_name = EXCLUDED.agency_name, contact_phone = EXCLUDED.contact_phone, city = EXCLUDED.city,
			country = EXCLUDED.country, markup_override_percent = EXCLUDED.markup_override_percent,
			is_active = EXCLUDED.is_active, updated_at = CURRENT_TIMESTAMP
	`, userID, agencyName, phone, city, country, markup, active)
	return err
}

func (PostgresAdminAgentRepo) CountAgentBookings(ctx context.Context, userID int64) (int64, error) {
	return db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM bookings WHERE agent_id = ?", userID)
}

func (PostgresAdminAgentRepo) DeleteUser(ctx context.Context, user *models.User) error {
	return model.Delete(ctx, user)
}
