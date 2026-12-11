package auditlogs

import (
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/rbac"
)

func Index(r *web.Request) *web.Response {
	restricted, allowedHotelIDs, err := rbac.AdminHotelScope(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	hotelIDStr := strings.TrimSpace(r.URL.Query().Get("hotel_id"))
	entityType := strings.TrimSpace(r.URL.Query().Get("entity_type"))
	q := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("q")))

	var logs []models.AuditLog
	if restricted && len(allowedHotelIDs) == 0 {
		logs = []models.AuditLog{}
	} else if restricted {
		logs, err = db.Select[models.AuditLog](r, `
			SELECT * FROM audit_logs
			WHERE hotel_id IN (?)
			ORDER BY created_at DESC, id DESC
			LIMIT 250
		`, db.In(allowedHotelIDs))
	} else {
		logs, err = db.Select[models.AuditLog](r, `
			SELECT * FROM audit_logs
			ORDER BY created_at DESC, id DESC
			LIMIT 250
		`)
	}
	if err != nil {
		return web.Fail(err)
	}
	if logs == nil {
		logs = []models.AuditLog{}
	}

	hotelID, _ := strconv.ParseInt(hotelIDStr, 10, 64)
	filtered := make([]models.AuditLog, 0, len(logs))
	for _, entry := range logs {
		if restricted && (entry.HotelID == nil || !slices.Contains(allowedHotelIDs, *entry.HotelID)) {
			continue
		}
		if hotelID > 0 && (entry.HotelID == nil || *entry.HotelID != hotelID) {
			continue
		}
		if entityType != "" && entityType != "all" && entry.EntityType != entityType {
			continue
		}
		if q != "" {
			hotelName := ""
			if entry.HotelName != nil {
				hotelName = *entry.HotelName
			}
			hay := strings.ToLower(entry.ActorName + " " + entry.ActorEmail + " " + entry.Action + " " + entry.Summary + " " + hotelName)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		filtered = append(filtered, entry)
	}

	hotelQuery := model.Query[models.Hotel]().OrderBy("name")
	if restricted {
		if len(allowedHotelIDs) == 0 {
			hotelQuery = hotelQuery.WhereEq("id", -1)
		} else {
			hotelQuery = hotelQuery.WhereIn("id", allowedHotelIDs)
		}
	}
	hotels, err := hotelQuery.Get(r)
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
