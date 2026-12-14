package audit

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"

	"app/models"
	"app/rbac"
)

type Entry struct {
	HotelID    *int64
	HotelName  *string
	EntityType string
	EntityID   *int64
	Action     string
	Summary    string
	OldValues  any
	NewValues  any
}

// Record persists an immutable audit log entry in PostgreSQL.
// It automatically resolves the authenticated actor from ctx.
func Record(ctx context.Context, e Entry) {
	actor := models.CurrentUser(ctx)
	var actorID *int64
	actorName, actorEmail, actorRole := "System", "system@tripfactory.local", "system"
	if actor != nil {
		id := actor.ID
		actorID = &id
		actorName = actor.Name
		actorEmail = actor.Email
		if r, err := rbac.UserRole(ctx, actor); err == nil && r != "" {
			actorRole = r
		}
	}

	oldJSON := marshalJSON(e.OldValues)
	newJSON := marshalJSON(e.NewValues)

	_, _ = db.Exec(ctx, `
		INSERT INTO audit_logs (
			actor_id, actor_name, actor_email, actor_role,
			hotel_id, hotel_name, entity_type, entity_id,
			action, summary, old_values, new_values, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`,
		actorID, actorName, actorEmail, actorRole,
		e.HotelID, e.HotelName, e.EntityType, e.EntityID,
		e.Action, e.Summary, oldJSON, newJSON,
	)
}

func Int64Ptr(v int64) *int64   { return &v }
func StrPtr(v string) *string   { return &v }

func marshalJSON(v any) *string {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	s := string(b)
	return &s
}
