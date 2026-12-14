package repositories

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type AgentBookingStats struct {
	TotalBookings     int64  `json:"total_bookings" db:"total_bookings"`
	ConfirmedBookings int64  `json:"confirmed_bookings" db:"confirmed_bookings"`
	CancelledBookings int64  `json:"cancelled_bookings" db:"cancelled_bookings"`
	TotalRoomsBooked  int64  `json:"total_rooms_booked" db:"total_rooms_booked"`
	ConfirmedSpend    string `json:"confirmed_spend" db:"confirmed_spend"`
}

type AuthRepository interface {
	FindUserByEmail(ctx context.Context, email string) (*models.User, error)
	FindUserByID(ctx context.Context, userID int64) (*models.User, error)
	FindRoleNameByID(ctx context.Context, roleID int64) (string, error)
	UpdateUserName(ctx context.Context, user *models.User, name string) error
	UpdateUserPassword(ctx context.Context, user *models.User, hashedPassword string) error
	UpdateAgentProfile(ctx context.Context, userID int64, agencyName string, phone, city, country *string) (*models.AgentProfile, error)
	GetAgentBookingStats(ctx context.Context, agentID int64) (AgentBookingStats, error)
	CreateAPIToken(ctx context.Context, userID int64, name, tokenHash string, expiresAt time.Time) error
	DeleteAPITokenByHash(ctx context.Context, tokenHash string) error
	FindAPITokenByHash(ctx context.Context, tokenHash string) (*models.APIToken, error)
	DeleteAPITokenByID(ctx context.Context, tokenID int64) error
	TouchAPIToken(ctx context.Context, tokenID int64) error
}

type PostgresAuthRepo struct{}

func (PostgresAuthRepo) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	u, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (PostgresAuthRepo) FindUserByID(ctx context.Context, userID int64) (*models.User, error) {
	u, err := model.Query[models.User]().Find(ctx, userID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (PostgresAuthRepo) FindRoleNameByID(ctx context.Context, roleID int64) (string, error) {
	return db.SelectOne[string](ctx, "SELECT name FROM roles WHERE id = ?", roleID)
}

func (PostgresAuthRepo) UpdateUserName(ctx context.Context, user *models.User, name string) error {
	return model.Update(ctx, user, db.Values{"name": name})
}

func (PostgresAuthRepo) UpdateUserPassword(ctx context.Context, user *models.User, hashedPassword string) error {
	return model.Update(ctx, user, db.Values{"password": hashedPassword})
}

func (PostgresAuthRepo) UpdateAgentProfile(ctx context.Context, userID int64, agencyName string, phone, city, country *string) (*models.AgentProfile, error) {
	p, err := model.Query[models.AgentProfile]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if agencyName == "" {
		agencyName = p.AgencyName
	}
	if err := model.Update(ctx, &p, db.Values{
		"agency_name":   agencyName,
		"contact_phone": phone,
		"city":          city,
		"country":       country,
	}); err != nil {
		return nil, err
	}
	return &p, nil
}

func (PostgresAuthRepo) GetAgentBookingStats(ctx context.Context, agentID int64) (AgentBookingStats, error) {
	return db.SelectOne[AgentBookingStats](ctx, `
		SELECT
			COUNT(*) AS total_bookings,
			COUNT(*) FILTER (WHERE status = 'confirmed') AS confirmed_bookings,
			COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled_bookings,
			COALESCE(SUM(rooms_count) FILTER (WHERE status = 'confirmed'), 0) AS total_rooms_booked,
			COALESCE(SUM(b2b_total) FILTER (WHERE status = 'confirmed'), 0)::text AS confirmed_spend
		FROM bookings
		WHERE agent_id = ?
	`, agentID)
}

func (PostgresAuthRepo) CreateAPIToken(ctx context.Context, userID int64, name, tokenHash string, expiresAt time.Time) error {
	_, err := db.Exec(ctx, `
		INSERT INTO api_tokens (user_id, name, token_hash, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`, userID, name, tokenHash, expiresAt)
	return err
}

func (PostgresAuthRepo) DeleteAPITokenByHash(ctx context.Context, tokenHash string) error {
	_, err := db.Exec(ctx, "DELETE FROM api_tokens WHERE token_hash = ?", tokenHash)
	return err
}

func (PostgresAuthRepo) FindAPITokenByHash(ctx context.Context, tokenHash string) (*models.APIToken, error) {
	tok, err := model.Query[models.APIToken]().WhereEq("token_hash", tokenHash).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &tok, nil
}

func (PostgresAuthRepo) DeleteAPITokenByID(ctx context.Context, tokenID int64) error {
	_, err := db.Exec(ctx, "DELETE FROM api_tokens WHERE id = ?", tokenID)
	return err
}

func (PostgresAuthRepo) TouchAPIToken(ctx context.Context, tokenID int64) error {
	_, err := db.Exec(ctx, "UPDATE api_tokens SET last_used_at = CURRENT_TIMESTAMP WHERE id = ?", tokenID)
	return err
}
