package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/hash"

	"app/models"
	"app/rbac"
	"app/repositories"
)

const defaultTokenTTL = 30 * 24 * time.Hour

type AuthService struct {
	auth   repositories.AuthRepository
	agents repositories.AgentProfileRepository
}

func NewAuthService(auth repositories.AuthRepository, agents repositories.AgentProfileRepository) *AuthService {
	return &AuthService{auth: auth, agents: agents}
}

func HashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

func (s *AuthService) IssueAPIToken(ctx context.Context, userID int64, name string) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generating token bytes: %w", err)
	}
	plain := hex.EncodeToString(buf)
	if name == "" {
		name = "B2B Agent Portal"
	}
	if err := s.auth.CreateAPIToken(ctx, userID, name, HashToken(plain), time.Now().UTC().Add(defaultTokenTTL)); err != nil {
		return "", fmt.Errorf("storing api token: %w", err)
	}
	return plain, nil
}

func (s *AuthService) RevokeAPIToken(ctx context.Context, plain string) error {
	if plain == "" {
		return nil
	}
	return s.auth.DeleteAPITokenByHash(ctx, HashToken(plain))
}

func (s *AuthService) ResolveBearerUser(ctx context.Context, plain string) (*models.User, error) {
	if plain == "" {
		return nil, nil
	}
	tok, err := s.auth.FindAPITokenByHash(ctx, HashToken(plain))
	if err != nil || tok == nil {
		return nil, err
	}
	if tok.ExpiresAt != nil && tok.ExpiresAt.Before(time.Now().UTC()) {
		_ = s.auth.DeleteAPITokenByID(ctx, tok.ID)
		return nil, nil
	}
	user, err := s.auth.FindUserByID(ctx, tok.UserID)
	if err != nil || user == nil {
		return nil, err
	}
	_ = s.auth.TouchAPIToken(ctx, tok.ID)
	return user, nil
}

type AgentLoginResult struct {
	Token  string               `json:"token"`
	Role   string               `json:"role"`
	User   models.User          `json:"user"`
	Agency *models.AgentProfile `json:"agency"`
}

func (s *AuthService) LoginAgent(ctx context.Context, email, password, deviceName string) (*AgentLoginResult, string, error) {
	user, err := s.auth.FindUserByEmail(ctx, strings.TrimSpace(strings.ToLower(email)))
	if err != nil {
		return nil, "", err
	}
	if user == nil || !hash.Check(password, user.Password) {
		return nil, "", &ValidationError{Field: "email", Message: "Invalid email or password."}
	}
	isAgentPortal, err := rbac.HasPortalAccess(ctx, user, "agent")
	if err != nil {
		return nil, "", err
	}
	if !isAgentPortal {
		return nil, "Only approved Travel Agent accounts can access the B2B Booking Portal API.", ErrForbidden
	}
	roleName, _ := rbac.UserRole(ctx, user)
	profile, err := s.agents.FindByUserID(ctx, user.ID)
	if err != nil {
		return nil, "", err
	}
	if profile != nil && !profile.IsActive {
		return nil, "Your Travel Agency account is currently suspended. Contact TripFactory Admin.", ErrForbidden
	}
	token, err := s.IssueAPIToken(ctx, user.ID, strings.TrimSpace(deviceName))
	if err != nil {
		return nil, "", err
	}
	return &AgentLoginResult{Token: token, Role: roleName, User: *user, Agency: profile}, "", nil
}

func (s *AuthService) AgentMe(ctx context.Context, user *models.User) (map[string]any, error) {
	roleName, err := rbac.UserRole(ctx, user)
	if err != nil {
		return nil, err
	}
	profile, err := s.agents.FindByUserID(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	stats, err := s.auth.GetAgentBookingStats(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"user": user, "role": roleName, "agency": profile, "stats": stats,
	}, nil
}

func (s *AuthService) UpdateAgentAccount(ctx context.Context, user *models.User, name, agencyName string, phone, city, country *string) (*models.AgentProfile, error) {
	if err := s.auth.UpdateUserName(ctx, user, strings.TrimSpace(name)); err != nil {
		return nil, err
	}
	return s.auth.UpdateAgentProfile(ctx, user.ID, strings.TrimSpace(agencyName), trimOptStr(phone), trimOptStr(city), trimOptStr(country))
}

func (s *AuthService) ChangePassword(ctx context.Context, user *models.User, currentPassword, newPassword, confirmPassword string) error {
	if !hash.Check(currentPassword, user.Password) {
		return &ValidationError{Field: "current_password", Message: "Current password is incorrect."}
	}
	if newPassword != confirmPassword {
		return &ValidationError{Field: "password_confirmation", Message: "Password confirmation does not match."}
	}
	hashed, err := hash.Make(ctx, newPassword)
	if err != nil {
		return err
	}
	return s.auth.UpdateUserPassword(ctx, user, hashed)
}

func (s *AuthService) ResolveRoleName(ctx context.Context, roleID int64) (string, error) {
	return s.auth.FindRoleNameByID(ctx, roleID)
}

func trimOptStr(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}
