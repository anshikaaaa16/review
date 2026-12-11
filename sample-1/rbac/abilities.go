package rbac

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func Can(permissionKey string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := HasPermission(ctx, user, permissionKey)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

func CanAny(permissionKeys ...string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := HasAnyPermission(ctx, user, permissionKeys...)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}

func IsRole(roleNames ...string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := HasRole(ctx, user, roleNames...)
		if err != nil {
			return err
		}

		return auth.Allow(allowed)
	}
}
