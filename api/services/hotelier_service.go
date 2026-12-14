package services

import (
	"context"

	"go.laravel.com/hash"

	"app/models"
	"app/rbac"
	"app/repositories"
)

type HotelierService struct {
	users repositories.UserRepository
}

func NewHotelierService(users repositories.UserRepository) *HotelierService {
	return &HotelierService{users: users}
}

func (s *HotelierService) List(ctx context.Context, actor *models.User) ([]models.User, map[int64]int64, error) {
	roleID, err := rbac.RoleIDByName(ctx, "hotelier")
	if err != nil {
		return nil, nil, err
	}
	restrictedH, allowedHIDs, err := rbac.AllowedHotelierIDs(ctx, actor)
	if err != nil {
		return nil, nil, err
	}
	users, err := s.users.ListHoteliers(ctx, roleID, restrictedH, allowedHIDs)
	if err != nil {
		return nil, nil, err
	}
	restrictedHotels, allowedHotelIDs, err := rbac.AdminHotelScope(ctx, actor)
	if err != nil {
		return nil, nil, err
	}
	counts, err := s.users.CountHotelsByHotelier(ctx, restrictedHotels, allowedHotelIDs)
	return users, counts, err
}

func (s *HotelierService) FindScoped(ctx context.Context, actor *models.User, hotelierID int64) (*models.User, error) {
	roleID, err := rbac.RoleIDByName(ctx, "hotelier")
	if err != nil {
		return nil, err
	}
	h, err := s.users.FindUserByRoleAndID(ctx, []int64{roleID}, hotelierID)
	if err != nil || h == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	if ok, err := rbac.CanAdminAccessHotelier(ctx, actor, h.ID); err != nil {
		return nil, err
	} else if !ok {
		return nil, ErrNotFound
	}
	return h, nil
}

func (s *HotelierService) Create(ctx context.Context, actor *models.User, name, email, password string) (*models.User, error) {
	roleID, err := rbac.RoleIDByName(ctx, "hotelier")
	if err != nil {
		return nil, err
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}
	h := models.User{Name: name, Email: email, Password: hashed, RoleID: &roleID}
	var createdBy *int64
	if actor != nil {
		createdBy = &actor.ID
	}
	dup, err := s.users.CreateHotelier(ctx, &h, createdBy)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, &ValidationError{Field: "email", Message: "The email has already been taken."}
	}
	return &h, nil
}

func (s *HotelierService) Update(ctx context.Context, hotelier *models.User, vals map[string]any, rawPassword *string) error {
	if rawPassword != nil {
		hashed, err := hash.Make(ctx, *rawPassword)
		if err != nil {
			return err
		}
		vals["password"] = hashed
	}
	dup, err := s.users.UpdateUserProfile(ctx, hotelier, vals)
	if err != nil {
		return err
	}
	if dup {
		return &ValidationError{Field: "email", Message: "The email has already been taken."}
	}
	return nil
}

func (s *HotelierService) Delete(ctx context.Context, actor *models.User, hotelierID int64) error {
	h, err := s.FindScoped(ctx, actor, hotelierID)
	if err != nil {
		return err
	}
	if err := s.users.DeleteUserModel(ctx, h); err != nil {
		return err
	}
	rbac.InvalidateUser(h.ID)
	return nil
}
