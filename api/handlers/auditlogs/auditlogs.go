package auditlogs

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	hotelIDStr := strings.TrimSpace(r.URL.Query().Get("hotel_id"))
	entityType := strings.TrimSpace(r.URL.Query().Get("entity_type"))
	q := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("q")))

	filtered, hotels, err := services.From(r).Dashboards.AuditLogs(r, models.CurrentUser(r), hotelIDStr, entityType, q)
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"audit_logs": filtered, "total": len(filtered)})
	}
	return inertia.Render("Admin/AuditLogs/Index", inertia.Props{
		"logs":    filtered,
		"hotels":  hotels,
		"filters": map[string]string{"hotel_id": hotelIDStr, "entity_type": entityType, "q": q},
	})
}
