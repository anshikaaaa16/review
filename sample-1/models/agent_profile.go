package models

import (
	"time"

	"go.laravel.com/numeric"
)

type AgentProfile struct {
	ID                    int64            `json:"id"`
	UserID                int64            `json:"user_id"`
	AgencyName            string           `json:"agency_name"`
	ContactPhone          *string          `json:"contact_phone"`
	City                  *string          `json:"city"`
	Country               *string          `json:"country"`
	MarkupOverridePercent *numeric.Decimal `json:"markup_override_percent"`
	IsActive              bool             `json:"is_active" db:",default"`
	CreatedAt             time.Time        `json:"created_at"`
	UpdatedAt             time.Time        `json:"updated_at"`
}

func (AgentProfile) TableName() string {
	return "agent_profiles"
}
