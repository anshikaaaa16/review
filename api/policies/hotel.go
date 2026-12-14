package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/rbac"
)

func ViewHotel(hotel *models.Hotel) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := rbac.HasPermission(ctx, user, models.PermissionHotelView)
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Allow(false)
		}

		role, err := rbac.UserRole(ctx, user)
		if err != nil {
			return err
		}
		if models.IsAdminRole(role) {
			canAccess, err := rbac.CanAdminAccessHotel(ctx, user, hotel.ID)
			if err != nil {
				return err
			}
			if !canAccess {
				return auth.DenyAsNotFound()
			}
			return nil
		}

		if hotel.HotelierID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func UpdateHotel(hotel *models.Hotel) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := rbac.HasPermission(ctx, user, models.PermissionHotelUpdate)
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Allow(false)
		}

		role, err := rbac.UserRole(ctx, user)
		if err != nil {
			return err
		}
		if role == models.RoleSuperAdmin {
			return nil
		}

		if hotel.HotelierID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func DeleteHotel(hotel *models.Hotel) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := rbac.HasPermission(ctx, user, models.PermissionHotelDelete)
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Allow(false)
		}

		role, err := rbac.UserRole(ctx, user)
		if err != nil {
			return err
		}
		if models.IsAdminRole(role) {
			canAccess, err := rbac.CanAdminAccessHotel(ctx, user, hotel.ID)
			if err != nil {
				return err
			}
			if !canAccess {
				return auth.DenyAsNotFound()
			}
			return nil
		}

		if hotel.HotelierID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
