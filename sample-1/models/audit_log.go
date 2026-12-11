package models

import "time"

type AuditLog struct {
	ID         int64     `json:"id"`
	ActorID    *int64    `json:"actor_id"`
	ActorName  string    `json:"actor_name"`
	ActorEmail string    `json:"actor_email"`
	ActorRole  string    `json:"actor_role"`
	HotelID    *int64    `json:"hotel_id"`
	HotelName  *string   `json:"hotel_name"`
	EntityType string    `json:"entity_type"`
	EntityID   *int64    `json:"entity_id"`
	Action     string    `json:"action"`
	Summary    string    `json:"summary"`
	OldValues  *string   `json:"old_values"`
	NewValues  *string   `json:"new_values"`
	CreatedAt  time.Time `json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}
