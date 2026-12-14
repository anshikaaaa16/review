package repositories

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func (PostgresUserRepo) InsertUser(ctx context.Context, name, email, hashed string, roleID int64, scope string) (int64, error) {
	return db.SelectOne[int64](ctx,
		"INSERT INTO users (name, email, password, role_id, hotel_scope, created_at, updated_at) VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) RETURNING id",
		name, email, hashed, roleID, scope,
	)
}

func (PostgresUserRepo) CreateHotelier(ctx context.Context, u *models.User, createdBy *int64) (bool, error) {
	if err := model.Create(ctx, u); err != nil {
		if db.IsUniqueViolation(err) {
			return true, nil
		}
		return false, err
	}
	if createdBy != nil {
		_, _ = db.Exec(ctx, "UPDATE users SET created_by = ? WHERE id = ?", *createdBy, u.ID)
	}
	return false, nil
}

func (PostgresUserRepo) UpdateUserProfile(ctx context.Context, user *models.User, vals map[string]any) (bool, error) {
	err := model.Update(ctx, user, db.Values(vals))
	if db.IsUniqueViolation(err) {
		return true, nil
	}
	return false, err
}

func (PostgresUserRepo) UpdateUserAccount(ctx context.Context, id int64, name, email string, hashed *string, roleID int64, scope string) error {
	if hashed != nil {
		_, err := db.Exec(ctx, "UPDATE users SET name = ?, email = ?, password = ?, role_id = ?, hotel_scope = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", name, email, *hashed, roleID, scope, id)
		return err
	}
	_, err := db.Exec(ctx, "UPDATE users SET name = ?, email = ?, role_id = ?, hotel_scope = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", name, email, roleID, scope, id)
	return err
}

func (PostgresUserRepo) DeleteUserModel(ctx context.Context, u *models.User) error {
	return model.Delete(ctx, u)
}

func (PostgresUserRepo) ClearUserOverrides(ctx context.Context, userID int64) error {
	_, _ = db.Exec(ctx, "DELETE FROM user_permissions WHERE user_id = ?", userID)
	_, _ = db.Exec(ctx, "DELETE FROM admin_hotels WHERE admin_id = ?", userID)
	return nil
}

func (PostgresUserRepo) SyncUserPermissions(ctx context.Context, userID int64, enabledNames []string) error {
	allPerms, err := db.Select[models.Permission](ctx, "SELECT * FROM permissions")
	if err != nil {
		return err
	}
	for _, p := range allPerms {
		granted := slices.Contains(enabledNames, p.Name)
		if _, err := db.Exec(ctx, `
			INSERT INTO user_permissions (user_id, permission_id, granted, created_at, updated_at)
			VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (user_id, permission_id) DO UPDATE SET granted = EXCLUDED.granted, updated_at = CURRENT_TIMESTAMP
		`, userID, p.ID, granted); err != nil {
			return err
		}
	}
	return nil
}

func (PostgresUserRepo) SyncAdminHotels(ctx context.Context, adminID int64, scope string, hotelIDs []int64) error {
	if _, err := db.Exec(ctx, "DELETE FROM admin_hotels WHERE admin_id = ?", adminID); err != nil {
		return err
	}
	if scope != "assigned" || len(hotelIDs) == 0 {
		return nil
	}
	seen := map[int64]struct{}{}
	for _, hid := range hotelIDs {
		if hid <= 0 {
			continue
		}
		if _, dup := seen[hid]; dup {
			continue
		}
		seen[hid] = struct{}{}
		exists, err := db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM hotels WHERE id = ?)", hid)
		if err != nil || !exists {
			if err != nil {
				return err
			}
			continue
		}
		if _, err := db.Exec(ctx, "INSERT INTO admin_hotels (admin_id, hotel_id, created_at) VALUES (?, ?, CURRENT_TIMESTAMP) ON CONFLICT (admin_id, hotel_id) DO NOTHING", adminID, hid); err != nil {
			return err
		}
	}
	return nil
}
