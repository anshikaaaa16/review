package rbac

import (
	"context"
	"slices"

	"go.laravel.com/db"

	"app/models"
)

const (
	HotelScopeAll      = "all"
	HotelScopeAssigned = "assigned"
)

// AdminHotelScope returns (restricted, allowedHotelIDs, err).
// SuperAdmin and global Admins (hotel_scope = 'all') return (false, nil, nil).
// Scoped Admins (hotel_scope = 'assigned') return (true, assignedHotelIDs, nil).
func AdminHotelScope(ctx context.Context, user *models.User) (bool, []int64, error) {
	if user == nil {
		return true, []int64{}, nil
	}
	role, err := UserRoleRecord(ctx, user)
	if err != nil {
		return false, nil, err
	}
	if role == nil {
		return true, []int64{}, nil
	}
	if role.IsSuperAdmin {
		return false, nil, nil
	}
	if role.PortalAccess != "admin" {
		return false, nil, nil
	}

	scope, err := db.SelectOne[string](ctx, "SELECT COALESCE(hotel_scope, 'all') FROM users WHERE id = ?", user.ID)
	if err != nil {
		return false, nil, err
	}
	if scope != HotelScopeAssigned {
		return false, nil, nil
	}

	ids, err := db.Select[int64](ctx, "SELECT hotel_id FROM admin_hotels WHERE admin_id = ? ORDER BY hotel_id", user.ID)
	if err != nil {
		return false, nil, err
	}
	if ids == nil {
		ids = []int64{}
	}
	return true, ids, nil
}

// CanAdminAccessHotel returns true if the admin/superadmin is allowed to view/manage hotelID.
func CanAdminAccessHotel(ctx context.Context, user *models.User, hotelID int64) (bool, error) {
	restricted, allowed, err := AdminHotelScope(ctx, user)
	if err != nil {
		return false, err
	}
	if !restricted {
		return true, nil
	}
	return slices.Contains(allowed, hotelID), nil
}

// AssignHotelToAdmin links a hotel to a scoped admin (idempotent).
func AssignHotelToAdmin(ctx context.Context, adminID, hotelID int64) error {
	_, err := db.Exec(ctx, `
		INSERT INTO admin_hotels (admin_id, hotel_id, created_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT (admin_id, hotel_id) DO NOTHING
	`, adminID, hotelID)
	return err
}

// AllowedHotelierIDs returns (restricted, hotelierIDs, err) for a user.
// SuperAdmin and Global Admins return (false, nil, nil).
// Scoped Admins only see hoteliers they created OR who own one of their assigned hotels.
func AllowedHotelierIDs(ctx context.Context, user *models.User) (bool, []int64, error) {
	restricted, _, err := AdminHotelScope(ctx, user)
	if err != nil {
		return false, nil, err
	}
	if !restricted {
		return false, nil, nil
	}

	hotelierRoleID, err := RoleIDByName(ctx, "hotelier")
	if err != nil {
		return false, nil, err
	}

	ids, err := db.Select[int64](ctx, `
		SELECT DISTINCT u.id
		FROM users u
		WHERE u.role_id = ?
		  AND (
		      u.created_by = ?
		      OR EXISTS (
		          SELECT 1
		          FROM hotels h
		          INNER JOIN admin_hotels ah ON ah.hotel_id = h.id
		          WHERE h.hotelier_id = u.id AND ah.admin_id = ?
		      )
		  )
		ORDER BY u.id
	`, hotelierRoleID, user.ID, user.ID)
	if err != nil {
		return false, nil, err
	}
	if ids == nil {
		ids = []int64{}
	}
	return true, ids, nil
}

// CanAdminAccessHotelier returns true if the admin/superadmin is allowed to access hotelierID.
func CanAdminAccessHotelier(ctx context.Context, user *models.User, hotelierID int64) (bool, error) {
	restricted, allowed, err := AllowedHotelierIDs(ctx, user)
	if err != nil {
		return false, err
	}
	if !restricted {
		return true, nil
	}
	return slices.Contains(allowed, hotelierID), nil
}

// HotelierCreatorAdminID returns the admin ID who created the hotelier (if any and if scoped).
func HotelierCreatorAdminID(ctx context.Context, hotelierID int64) (int64, bool, error) {
	type row struct {
		CreatedBy  *int64 `db:"created_by"`
		HotelScope string `db:"hotel_scope"`
	}
	res, err := db.SelectOne[row](ctx, `
		SELECT h.created_by, COALESCE(a.hotel_scope, 'all') AS hotel_scope
		FROM users h
		LEFT JOIN users a ON a.id = h.created_by
		WHERE h.id = ?
	`, hotelierID)
	if db.IsNotFound(err) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if res.CreatedBy == nil || res.HotelScope != HotelScopeAssigned {
		return 0, false, nil
	}
	return *res.CreatedBy, true, nil
}
