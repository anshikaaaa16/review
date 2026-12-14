package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addRBACFlagsToRoles(ctx context.Context) error {
	if _, err := db.Exec(ctx, `
		ALTER TABLE roles
			ADD COLUMN IF NOT EXISTS is_superadmin BOOLEAN NOT NULL DEFAULT false,
			ADD COLUMN IF NOT EXISTS portal_access VARCHAR(32) NOT NULL DEFAULT 'admin'
	`); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		UPDATE roles SET is_superadmin = true, portal_access = 'admin' WHERE LOWER(name) = 'superadmin';
		UPDATE roles SET is_superadmin = false, portal_access = 'admin' WHERE LOWER(name) = 'admin';
		UPDATE roles SET is_superadmin = false, portal_access = 'hotelier' WHERE LOWER(name) = 'hotelier';
		UPDATE roles SET is_superadmin = false, portal_access = 'agent' WHERE LOWER(name) = 'agent';
	`); err != nil {
		return err
	}

	return nil
}
