package services

import (
	"context"

	"app/models"
	"app/repositories"
)

type AccountService struct {
	users repositories.UserRepository
}

func NewAccountService(users repositories.UserRepository) *AccountService {
	return &AccountService{users: users}
}

func (s *AccountService) UpdateOwnProfile(ctx context.Context, user *models.User, vals map[string]any) error {
	dup, err := s.users.UpdateUserProfile(ctx, user, vals)
	if err != nil {
		return err
	}
	if dup {
		return &ValidationError{Field: "email", Message: "The email has already been taken."}
	}
	return nil
}
