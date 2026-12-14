package services

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"app/models"
	"app/rbac"
	"app/repositories"
)

type DashboardService struct {
	repo repositories.DashboardRepository
}

func NewDashboardService(repo repositories.DashboardRepository) *DashboardService {
	return &DashboardService{repo: repo}
}

func (s *DashboardService) AdminDashboard(ctx context.Context, user *models.User) (map[string]any, error) {
	hotelierRoleID, err := rbac.RoleIDByName(ctx, models.RoleHotelier)
	if err != nil {
		return nil, err
	}
	restrictedH, allowedHIDs, err := rbac.AllowedHotelierIDs(ctx, user)
	if err != nil {
		return nil, err
	}
	hoteliers, err := s.repo.ListHoteliersByScope(ctx, hotelierRoleID, restrictedH, allowedHIDs)
	if err != nil {
		return nil, err
	}
	restricted, allowedHotelIDs, err := rbac.AdminHotelScope(ctx, user)
	if err != nil {
		return nil, err
	}
	hotelScope := rbac.HotelScopeAll
	if restricted {
		hotelScope = rbac.HotelScopeAssigned
	}
	m, err := s.repo.LoadAdminMetrics(ctx, restricted, allowedHotelIDs)
	if err != nil {
		return nil, err
	}
	hotelCounts := make(map[int64]int64, len(m.CountRows))
	for _, row := range m.CountRows {
		hotelCounts[row.HotelierID] = row.Total
	}
	return map[string]any{
		"stats": map[string]int{
			"hoteliers":        len(hoteliers),
			"hotels":           m.HotelCount,
			"activeHotels":     m.ActiveHotelCount,
			"roomTypes":        m.RoomTypeCount,
			"auditLogs":        m.AuditCount,
			"pendingApprovals": m.PendingApprovals,
		},
		"hoteliers":          hoteliers,
		"hotelCounts":        hotelCounts,
		"recentHotels":       m.RecentHotels,
		"recentAudits":       m.RecentAudits,
		"hotelScope":         hotelScope,
		"assignedHotelCount": len(allowedHotelIDs),
	}, nil
}

func (s *DashboardService) HotelierDashboard(ctx context.Context, hotelierID int64) (map[string]any, error) {
	hotels, err := s.repo.ListHotelierHotels(ctx, hotelierID)
	if err != nil {
		return nil, err
	}
	summaryRows, err := s.repo.ListHotelierSummaries(ctx, hotelierID)
	if err != nil {
		return nil, err
	}
	summaries := make(map[int64]repositories.HotelierHotelSummary, len(summaryRows))
	var totalRT, totalRooms, totalAllot int64
	for _, row := range summaryRows {
		summaries[row.HotelID] = row
		totalRT += row.RoomTypes
		totalRooms += row.TotalRooms
		totalAllot += row.TotalAllotment
	}
	return map[string]any{
		"hotels":         hotels,
		"hotelSummaries": summaries,
		"stats": map[string]int64{
			"hotels":         int64(len(hotels)),
			"roomTypes":      totalRT,
			"totalRooms":     totalRooms,
			"totalAllotment": totalAllot,
		},
	}, nil
}

func (s *DashboardService) AuditLogs(ctx context.Context, user *models.User, hotelIDStr, entityType, q string) ([]models.AuditLog, []models.Hotel, error) {
	restricted, allowedHotelIDs, err := rbac.AdminHotelScope(ctx, user)
	if err != nil {
		return nil, nil, err
	}
	logs, err := s.repo.ListAuditLogs(ctx, restricted, allowedHotelIDs)
	if err != nil {
		return nil, nil, err
	}
	hotelID, _ := strconv.ParseInt(strings.TrimSpace(hotelIDStr), 10, 64)
	entityType = strings.TrimSpace(entityType)
	q = strings.TrimSpace(strings.ToLower(q))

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
			hName := ""
			if entry.HotelName != nil {
				hName = *entry.HotelName
			}
			hay := strings.ToLower(entry.ActorName + " " + entry.ActorEmail + " " + entry.Action + " " + entry.Summary + " " + hName)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		filtered = append(filtered, entry)
	}
	hotels, err := s.repo.ListHotelsByScope(ctx, restricted, allowedHotelIDs)
	if err != nil {
		return nil, nil, err
	}
	return filtered, hotels, nil
}
