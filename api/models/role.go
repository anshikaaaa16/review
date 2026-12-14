package models

import "time"

// Role is a database-driven RBAC role. Capabilities and portal access are stored in PostgreSQL
// rather than hardcoded in Go constants so new roles can be introduced at runtime.
type Role struct {
	ID           int64     `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Description  *string   `json:"description" db:"description"`
	IsSuperAdmin bool      `json:"is_superadmin" db:"is_superadmin"`
	PortalAccess string    `json:"portal_access" db:"portal_access"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// Permission is a database-driven RBAC permission record.
type Permission struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Module      string    `json:"module" db:"module"`
	Description *string   `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
