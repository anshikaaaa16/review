package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/rbac"
)

func ViewHotel(hotel *models.Hotel) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := rbac.HasPermission(ctx, user, "hotel.view")
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Allow(false)
		}
		isAdminPortal, err := rbac.HasPortalAccess(ctx, user, "admin")
		if err != nil {
			return err
		}
		if isAdminPortal {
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
		allowed, err := rbac.HasPermission(ctx, user, "hotel.update")
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Allow(false)
		}
		isSuper, err := rbac.IsSuperAdmin(ctx, user)
		if err != nil {
			return err
		}
		if isSuper {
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
		allowed, err := rbac.HasPermission(ctx, user, "hotel.delete")
		if err != nil {
			return err
		}
		if !allowed {
			return auth.Allow(false)
		}
		isAdminPortal, err := rbac.HasPortalAccess(ctx, user, "admin")
		if err != nil {
			return err
		}
		if isAdminPortal {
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
