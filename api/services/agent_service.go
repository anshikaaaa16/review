package services

import (
	"context"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/numeric"

	"app/rbac"
	"app/repositories"
)

type CreateAgentInput struct {
	Name, Email, Password, AgencyName string
	Phone, City, Country              *string
	MarkupOverridePercent             *numeric.Decimal
}

type UpdateAgentInput struct {
	AgencyName            string
	Phone, City, Country  *string
	MarkupOverridePercent *numeric.Decimal
	IsActive              bool
}

type AgentService struct {
	tx     repositories.TxRunner
	agents repositories.AdminAgentRepository
}

func NewAgentService(tx repositories.TxRunner, agents repositories.AdminAgentRepository) *AgentService {
	return &AgentService{tx: tx, agents: agents}
}

func (s *AgentService) List(ctx context.Context) ([]repositories.AdminAgentRow, error) {
	roleID, err := rbac.RoleIDByName(ctx, "agent")
	if err != nil {
		return nil, err
	}
	return s.agents.ListAgents(ctx, roleID)
}

func (s *AgentService) Create(ctx context.Context, in CreateAgentInput) error {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	exists, err := s.agents.EmailExists(ctx, email)
	if err != nil {
		return err
	}
	if exists {
		return &ValidationError{Field: "email", Message: "An account with this email already exists."}
	}
	roleID, err := rbac.RoleIDByName(ctx, "agent")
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

func (s *AgentService) Update(ctx context.Context, agentID int64, in UpdateAgentInput) error {
	roleID, err := rbac.RoleIDByName(ctx, "agent")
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

func (s *AgentService) Delete(ctx context.Context, agentID int64) error {
	roleID, err := rbac.RoleIDByName(ctx, "agent")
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
	if err := s.agents.DeleteUser(ctx, u); err != nil {
		return err
	}
	rbac.InvalidateUser(u.ID)
	return nil
}
