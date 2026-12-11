package agentapi

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

type CalendarDay struct {
	Date               string          `json:"date"`
	Day                int             `json:"day"`
	Weekday            int             `json:"weekday"`
	IsPast             bool            `json:"is_past"`
	Status             string          `json:"status"` // available | low | sold_out | closed
	PlatformAllotment  int             `json:"platform_allotment"`
	BookedAllotment    int             `json:"booked_allotment"`
	RemainingAllotment int             `json:"remaining_allotment"`
	IsClosed           bool            `json:"is_closed"`
	B2BRate            numeric.Decimal `json:"b2b_rate"`
}

func AvailabilityCalendar(r *web.Request) *web.Response {
	hotel, err := model.Query[models.Hotel]().WhereEq("is_active", true).FromRoute(r, "hotel")
	if err != nil {
		return web.Fail(err)
	}

	roomTypes, err := db.Select[models.RoomType](r, `
		SELECT rt.*
		FROM room_types rt
		WHERE rt.hotel_id = ?
		  AND rt.is_active = true
		  AND EXISTS (
		      SELECT 1 FROM allotment_purchases ap
		      WHERE ap.room_type_id = rt.id AND ap.status = 'active' AND ap.end_date >= CURRENT_DATE
		  )
		ORDER BY rt.base_price ASC, rt.id ASC
	`, hotel.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(roomTypes) == 0 {
		return web.JSON(map[string]any{
			"hotel_id":   hotel.ID,
			"room_types": []any{},
			"days":       []CalendarDay{},
		})
	}

	reqRTID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("room_type_id")), 10, 64)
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
	if mStr := strings.TrimSpace(r.URL.Query().Get("month")); mStr != "" {
		if parsed, err := time.Parse("2006-01", mStr); err == nil {
			year, month = parsed.Year(), parsed.Month()
		}
	}

	firstTime := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	nextMonthTime := firstTime.AddDate(0, 1, 0)
	firstDate := date.Of(firstTime)
	lastDate := date.Of(nextMonthTime.AddDate(0, 0, -1))

	profile, err := LoadAgentProfile(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	var agentOverride *numeric.Decimal
	if profile != nil {
		agentOverride = profile.MarkupOverridePercent
	}

	invs, err := db.Select[models.RoomInventory](r, `
		SELECT * FROM room_inventories
		WHERE room_type_id = ? AND date >= ? AND date <= ?
		ORDER BY date
	`, selectedRT.ID, firstDate, lastDate)
	if err != nil {
		return web.Fail(err)
	}
	byDate := make(map[string]models.RoomInventory, len(invs))
	for _, inv := range invs {
		byDate[inv.Date.String()] = inv
	}

	days := make([]CalendarDay, 0, 31)
	for cur := firstTime; cur.Before(nextMonthTime); cur = cur.AddDate(0, 0, 1) {
		d := date.Of(cur)
		key := d.String()
		// Only dates with TripFactory-purchased room_inventories have bookable allotment.
		netRate, allot, booked, isClosed := selectedRT.BasePrice, 0, 0, false
		var expB2B *numeric.Decimal
		if inv, ok := byDate[key]; ok {
			netRate, expB2B, allot, booked, isClosed = inv.Price, inv.B2BPrice, inv.PlatformAllotment, inv.BookedAllotment, inv.IsClosed
		}

		rem := max(allot-booked, 0)
		status := "available"
		if isClosed {
			status = "closed"
			rem = 0
		} else if rem == 0 {
			status = "sold_out"
		} else if rem <= 2 {
			status = "low"
		}

		days = append(days, CalendarDay{
			Date:               key,
			Day:                cur.Day(),
			Weekday:            int(cur.Weekday()),
			IsPast:             d.Before(today),
			Status:             status,
			PlatformAllotment:  allot,
			BookedAllotment:    booked,
			RemainingAllotment: rem,
			IsClosed:           isClosed,
			B2BRate:            ComputeB2BRate(netRate, expB2B, selectedRT.B2BMarkupPercent, agentOverride),
		})
	}

	mode := selectedRT.BookingMode
	if mode == "" {
		mode = models.BookingModeInstant
	}

	return web.JSON(map[string]any{
		"hotel_id":     hotel.ID,
		"month":        firstTime.Format("2006-01"),
		"month_label":  firstTime.Format("January 2006"),
		"room_type": map[string]any{
			"id":           selectedRT.ID,
			"name":         selectedRT.Name,
			"currency":     selectedRT.Currency,
			"booking_mode": mode,
		},
		"days": days,
	})
}
