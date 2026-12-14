package rbac

import (
	"context"
	"os"
	"sync"
	"time"

	"app/models"
)

// AuthSnapshot caches a user's resolved database Role and effective Permissions.
type AuthSnapshot struct {
	UserID      int64
	RoleID      int64
	Role        *models.Role
	Permissions []string
	PermSet     map[string]struct{}
	Items       []models.Permission
	ExpiresAt   time.Time
}

func (s *AuthSnapshot) HasPermission(key string) bool {
	if s == nil || s.Role == nil {
		return false
	}
	if s.Role.IsSuperAdmin {
		return true
	}
	_, ok := s.PermSet[key]
	return ok
}

type CacheStore struct {
	mu      sync.RWMutex
	ttl     time.Duration
	entries map[int64]*AuthSnapshot
	now     func() time.Time
}

func NewCacheStore(ttl time.Duration) *CacheStore {
	if ttl <= 0 {
		ttl = 60 * time.Second
	}
	return &CacheStore{
		ttl:     ttl,
		entries: make(map[int64]*AuthSnapshot),
		now:     time.Now,
	}
}

func (c *CacheStore) Get(userID, roleID int64) (*AuthSnapshot, bool) {
	c.mu.RLock()
	snap, ok := c.entries[userID]
	c.mu.RUnlock()
	if !ok || snap == nil || snap.RoleID != roleID || c.now().After(snap.ExpiresAt) {
		return nil, false
	}
	return snap, true
}

func (c *CacheStore) Set(snap *AuthSnapshot) {
	if snap == nil {
		return
	}
	snap.ExpiresAt = c.now().Add(c.ttl)
	c.mu.Lock()
	c.entries[snap.UserID] = snap
	c.mu.Unlock()
}

func (c *CacheStore) InvalidateUser(userID int64) {
	c.mu.Lock()
	delete(c.entries, userID)
	c.mu.Unlock()
}

func (c *CacheStore) InvalidateRole(roleID int64) {
	c.mu.Lock()
	for uid, snap := range c.entries {
		if snap == nil || snap.RoleID == roleID {
			delete(c.entries, uid)
		}
	}
	c.mu.Unlock()
}

func (c *CacheStore) InvalidateAll() {
	c.mu.Lock()
	clear(c.entries)
	c.mu.Unlock()
}

// GetOrLoad implements cache-first RBAC resolution: returns the cached snapshot when valid,
// otherwise invokes loader once and stores the result with TTL.
func (c *CacheStore) GetOrLoad(ctx context.Context, userID, roleID int64, loader func(context.Context) (*AuthSnapshot, error)) (*AuthSnapshot, error) {
	if snap, ok := c.Get(userID, roleID); ok {
		return snap, nil
	}
	snap, err := loader(ctx)
	if err != nil {
		return nil, err
	}
	if snap != nil {
		c.Set(snap)
	}
	return snap, nil
}

func configuredCacheTTL() time.Duration {
	if raw := os.Getenv("RBAC_CACHE_TTL"); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d > 0 {
			return d
		}
	}
	return 15 * time.Second
}

var defaultCache = NewCacheStore(configuredCacheTTL())

// InvalidateUser evicts a single user's cached role & permissions immediately after mutation.
func InvalidateUser(userID int64) { defaultCache.InvalidateUser(userID) }

// InvalidateRole evicts all cached users belonging to roleID immediately after role mutation.
func InvalidateRole(roleID int64) { defaultCache.InvalidateRole(roleID) }

// InvalidateAll clears the entire RBAC permission cache.
func InvalidateAll() { defaultCache.InvalidateAll() }
