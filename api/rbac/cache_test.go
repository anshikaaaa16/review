package rbac_test

import (
	"context"
	"testing"
	"time"

	"app/models"
	"app/rbac"
)

func TestCacheFirstPermissionResolutionAndInvalidation(t *testing.T) {
	store := rbac.NewCacheStore(5 * time.Minute)
	ctx := context.Background()

	loads := 0
	loader := func(context.Context) (*rbac.AuthSnapshot, error) {
		loads++
		return &rbac.AuthSnapshot{
			UserID:      42,
			RoleID:      2,
			Role:        &models.Role{ID: 2, Name: "finance", IsSuperAdmin: false, PortalAccess: "admin"},
			Permissions: []string{"booking.view", "audit.view"},
			PermSet:     map[string]struct{}{"booking.view": {}, "audit.view": {}},
		}, nil
	}

	// 1st call -> cache miss -> loads from DB once
	s1, err := store.GetOrLoad(ctx, 42, 2, loader)
	if err != nil || loads != 1 {
		t.Fatalf("expected 1 DB load, got loads=%d err=%v", loads, err)
	}
	if !s1.HasPermission("booking.view") || s1.HasPermission("admin.delete") {
		t.Fatalf("unexpected permissions on cached snapshot")
	}

	// 2nd call -> cache HIT -> zero DB queries!
	if _, err := store.GetOrLoad(ctx, 42, 2, loader); err != nil || loads != 1 {
		t.Fatalf("expected cache hit (loads=1), got loads=%d err=%v", loads, err)
	}

	// After user invalidation -> reloads fresh from DB
	store.InvalidateUser(42)
	if _, err := store.GetOrLoad(ctx, 42, 2, loader); err != nil || loads != 2 {
		t.Fatalf("expected reload after InvalidateUser (loads=2), got loads=%d err=%v", loads, err)
	}

	// After role invalidation -> evicts all users on role 2
	store.InvalidateRole(2)
	if _, err := store.GetOrLoad(ctx, 42, 2, loader); err != nil || loads != 3 {
		t.Fatalf("expected reload after InvalidateRole (loads=3), got loads=%d err=%v", loads, err)
	}

	// Role change on user (roleID 2 -> 9) automatically misses stale role cache
	if _, err := store.GetOrLoad(ctx, 42, 9, loader); err != nil || loads != 4 {
		t.Fatalf("expected reload on roleID change (loads=4), got loads=%d err=%v", loads, err)
	}
}
