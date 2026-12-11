package models

import "time"

const (
	PermissionHotelierView   = "hotelier.view"
	PermissionHotelierCreate = "hotelier.create"
	PermissionHotelierUpdate = "hotelier.update"
	PermissionHotelierDelete = "hotelier.delete"

	PermissionHotelView   = "hotel.view"
	PermissionHotelCreate = "hotel.create"
	PermissionHotelUpdate = "hotel.update"
	PermissionHotelDelete = "hotel.delete"

	PermissionAgentView   = "agent.view"
	PermissionAgentCreate = "agent.create"
	PermissionAgentUpdate = "agent.update"
	PermissionAgentDelete = "agent.delete"

	PermissionBookingView    = "booking.view"
	PermissionBookingCreate  = "booking.create"
	PermissionBookingCancel  = "booking.cancel"
	PermissionBookingApprove = "booking.approve"
	PermissionCatalogSearch  = "catalog.search"

	PermissionAdminView   = "admin.view"
	PermissionAdminCreate = "admin.create"
	PermissionAdminUpdate = "admin.update"
	PermissionAdminDelete = "admin.delete"

	PermissionAuditView      = "audit.view"
	PermissionBrandingManage = "branding.manage"
)

type Permission struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Module      string    `json:"module"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
