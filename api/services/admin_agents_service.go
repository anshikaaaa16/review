package services

import (
	"context"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/numeric"

	"app/models"
	"app/rbac"
	"app/repositories"
)

type AdminAgentService struct {
	tx       repositories.TxRunner
	agents   repositories.AdminAgentRepository
	curation repositories.HotelCurationRepository
}

func NewAdminAgentService(tx repositories.TxRunner, agents repositories.AdminAgentRepository, curation repositories.HotelCurationRepository) *AdminAgentService {
	return &AdminAgentService{tx: tx, agents: agents, curation: curation}
}

func (s *AdminAgentService) ListAgents(ctx context.Context) ([]repositories.AdminAgentRow, error) {
	roleID, err := rbac.RoleIDByName(ctx, models.RoleAgent)
	if err != nil {
		return nil, err
	}
	return s.agents.ListAgents(ctx, roleID)
}

type CreateAgentInput struct {
	Name, Email, Password, AgencyName string
	Phone, City, Country              *string
	MarkupOverridePercent             *numeric.Decimal
}

func (s *AdminAgentService) CreateAgent(ctx context.Context, in CreateAgentInput) error {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	exists, err := s.agents.EmailExists(ctx, email)
	if err != nil {
		return err
	}
	if exists {
		return &ValidationError{Field: "email", Message: "An account with this email already exists."}
	}
	roleID, err := rbac.RoleIDByName(ctx, models.RoleAgent)
	if err != nil {
		return err
	}
	hashed, err := hash.Make(ctx, in.Password)
	if err != nil {
		return err
	}
	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		return s.agents.CreateAgentUserAndProfile(txCtx, strings.TrimSpace(in.Name), email, hashed, roleID, strings.TrimSpace(in.AgencyName), trimOptStr(in.Phone), trimOptStr(in.City), trimOptStr(in.Country), in.MarkupOverridePercent)
	})
}

type UpdateAgentInput struct {
	AgencyName            string
	Phone, City, Country  *string
	MarkupOverridePercent *numeric.Decimal
	IsActive              bool
}

func (s *AdminAgentService) UpdateAgent(ctx context.Context, agentID int64, in UpdateAgentInput) error {
	roleID, err := rbac.RoleIDByName(ctx, models.RoleAgent)
	if err != nil {
		return err
	}
	u, err := s.agents.FindAgentUser(ctx, roleID, agentID)
	if err != nil || u == nil {
		if err == nil {
			err = ErrNotFound
		}
		return err
	}
	return s.agents.UpsertAgentProfile(ctx, u.ID, strings.TrimSpace(in.AgencyName), trimOptStr(in.Phone), trimOptStr(in.City), trimOptStr(in.Country), in.MarkupOverridePercent, in.IsActive)
}

func (s *AdminAgentService) DeleteAgent(ctx context.Context, agentID int64) error {
	roleID, err := rbac.RoleIDByName(ctx, models.RoleAgent)
	if err != nil {
		return err
	}
	u, err := s.agents.FindAgentUser(ctx, roleID, agentID)
	if err != nil || u == nil {
		if err == nil {
			err = ErrNotFound
		}
		return err
	}
	cnt, err := s.agents.CountAgentBookings(ctx, u.ID)
	if err != nil {
		return err
	}
	if cnt > 0 {
		return &ValidationError{Field: "agent", Message: "Cannot delete a travel agent with existing bookings. Suspend the account instead."}
	}
	return s.agents.DeleteUser(ctx, u)
}
