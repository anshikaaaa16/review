package services

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
)

type CalendarDay struct {
	Date               string          `json:"date"`
	Day                int             `json:"day"`
	Weekday            int             `json:"weekday"`
	IsPast             bool            `json:"is_past"`
	Status             string          `json:"status"`
	PlatformAllotment  int             `json:"platform_allotment"`
	BookedAllotment    int             `json:"booked_allotment"`
	RemainingAllotment int             `json:"remaining_allotment"`
	IsClosed           bool            `json:"is_closed"`
	B2BRate            numeric.Decimal `json:"b2b_rate"`
}

func (s *CatalogService) AvailabilityCalendar(ctx context.Context, agentID, hotelID, reqRTID int64, monthStr string) (map[string]any, error) {
	hotel, err := s.catalog.FindActiveHotel(ctx, hotelID)
	if err != nil {
		return nil, err
	}
	if hotel == nil {
		return nil, ErrNotFound
	}
	roomTypes, err := s.catalog.ListPurchasedRoomTypes(ctx, hotel.ID)
	if err != nil {
		return nil, err
	}
	if len(roomTypes) == 0 {
		return map[string]any{"hotel_id": hotel.ID, "room_types": []any{}, "days": []CalendarDay{}}, nil
	}
	selectedRT := roomTypes[0]
	if reqRTID > 0 {
		for _, rt := range roomTypes {
			if rt.ID == reqRTID {
				selectedRT = rt
				break
			}
		}
	}

	nowUTC := time.Now().UTC()
	today := date.Of(nowUTC)
	year, month := nowUTC.Year(), nowUTC.Month()
	if mStr := strings.TrimSpace(monthStr); mStr != "" {
		if parsed, err := time.Parse("2006-01", mStr); err == nil {
			year, month = parsed.Year(), parsed.Month()
		}
	}
	firstTime := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	nextMonthTime := firstTime.AddDate(0, 1, 0)
	firstDate := date.Of(firstTime)
	lastDate := date.Of(nextMonthTime.AddDate(0, 0, -1))

	agentOverride, err := s.agentMarkupOverride(ctx, agentID)
	if err != nil {
		return nil, err
	}
	invs, err := s.catalog.ListInventoriesInclusive(ctx, selectedRT.ID, firstDate, lastDate)
	if err != nil {
		return nil, err
	}
	byDate := make(map[string]models.RoomInventory, len(invs))
	for _, inv := range invs {
		byDate[inv.Date.String()] = inv
	}

	days := make([]CalendarDay, 0, 31)
	for cur := firstTime; cur.Before(nextMonthTime); cur = cur.AddDate(0, 0, 1) {
		d := date.Of(cur)
		key := d.String()
		netRate, allot, booked, isClosed := selectedRT.BasePrice, 0, 0, false
		var expB2B *numeric.Decimal
		if inv, ok := byDate[key]; ok {
			netRate, expB2B, allot, booked, isClosed = inv.Price, inv.B2BPrice, inv.PlatformAllotment, inv.BookedAllotment, inv.IsClosed
		}
		rem := max(allot-booked, 0)
		status := "available"
		if isClosed {
			status, rem = "closed", 0
		} else if rem == 0 {
			status = "sold_out"
		} else if rem <= 2 {
			status = "low"
		}
		days = append(days, CalendarDay{
			Date: key, Day: cur.Day(), Weekday: int(cur.Weekday()), IsPast: d.Before(today),
			Status: status, PlatformAllotment: allot, BookedAllotment: booked, RemainingAllotment: rem, IsClosed: isClosed,
			B2BRate: s.pricing.ComputeB2BRate(netRate, expB2B, selectedRT.B2BMarkupPercent, agentOverride),
		})
	}
	mode := selectedRT.BookingMode
	if mode == "" {
		mode = models.BookingModeInstant
	}
	return map[string]any{
		"hotel_id":    hotel.ID,
		"month":       firstTime.Format("2006-01"),
		"month_label": firstTime.Format("January 2006"),
		"room_type":   map[string]any{"id": selectedRT.ID, "name": selectedRT.Name, "currency": selectedRT.Currency, "booking_mode": mode},
		"days":        days,
	}, nil
}
