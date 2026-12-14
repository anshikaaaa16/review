package services

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/repositories"
)

type NightQuote struct {
	Date               string          `json:"date"`
	NetRate            numeric.Decimal `json:"-"`
	B2BRate            numeric.Decimal `json:"b2b_rate"`
	PlatformAllotment  int             `json:"platform_allotment"`
	BookedAllotment    int             `json:"booked_allotment"`
	RemainingAllotment int             `json:"remaining_allotment"`
	IsClosed           bool            `json:"is_closed"`
}

type RoomStayQuote struct {
	RoomTypeID         int64           `json:"room_type_id"`
	Name               string          `json:"name"`
	Description        *string         `json:"description"`
	MaxOccupancy       int             `json:"max_occupancy"`
	Currency           string          `json:"currency"`
	BookingMode        string          `json:"booking_mode"`
	RemainingAllotment int             `json:"remaining_allotment"`
	IsAvailable        bool            `json:"is_available"`
	UnavailableReason  string          `json:"unavailable_reason,omitempty"`
	AvgNightlyB2BRate  numeric.Decimal `json:"avg_nightly_b2b_rate"`
	TotalB2BPrice      numeric.Decimal `json:"total_b2b_price"`
	Nights             []NightQuote    `json:"nights"`
}

type CatalogService struct {
	catalog repositories.CatalogRepository
	agents  repositories.AgentProfileRepository
	pricing *PricingService
}

func NewCatalogService(catalog repositories.CatalogRepository, agents repositories.AgentProfileRepository, pricing *PricingService) *CatalogService {
	return &CatalogService{catalog: catalog, agents: agents, pricing: pricing}
}

func (s *CatalogService) Taxonomies(ctx context.Context) (repositories.CatalogTaxonomies, error) {
	return s.catalog.LoadTaxonomies(ctx)
}

func (s *CatalogService) agentMarkupOverride(ctx context.Context, agentID int64) (*numeric.Decimal, error) {
	profile, err := s.agents.FindByUserID(ctx, agentID)
	if err != nil || profile == nil {
		return nil, err
	}
	return profile.MarkupOverridePercent, nil
}

func (s *CatalogService) QuoteRoomTypes(
	ctx context.Context,
	roomTypes []models.RoomType,
	checkIn, checkOut date.Date,
	roomsNeeded, guestsCount int,
	agentOverride *numeric.Decimal,
) ([]RoomStayQuote, error) {
	if len(roomTypes) == 0 {
		return []RoomStayQuote{}, nil
	}
	rtIDs := make([]int64, len(roomTypes))
	for i, rt := range roomTypes {
		rtIDs[i] = rt.ID
	}
	invs, err := s.catalog.ListInventoriesForRoomTypes(ctx, rtIDs, checkIn, checkOut)
	if err != nil {
		return nil, err
	}
	byRoomDate := make(map[int64]map[string]models.RoomInventory, len(roomTypes))
	for _, inv := range invs {
		if byRoomDate[inv.RoomTypeID] == nil {
			byRoomDate[inv.RoomTypeID] = make(map[string]models.RoomInventory)
		}
		byRoomDate[inv.RoomTypeID][inv.Date.String()] = inv
	}

	today := date.Today(ctx)
	isPastCheckIn := checkIn.Before(today)
	nightsCount := checkIn.DaysUntil(checkOut)
	roomsDec := numeric.FromInt(int64(roomsNeeded))
	nightsDec := numeric.FromInt(int64(nightsCount))
	quotes := make([]RoomStayQuote, 0, len(roomTypes))

	for _, rt := range roomTypes {
		if !rt.IsActive {
			continue
		}
		nq := make([]NightQuote, 0, nightsCount)
		minRem, totalB2B, closed := -1, numeric.FromInt(0), false
		closedDate, soldOutDate := "", ""

		for day := checkIn; day.Before(checkOut); day = day.AddDays(1) {
			key := day.String()
			netRate, allot, booked, isClosed := rt.BasePrice, 0, 0, false
			var expB2B *numeric.Decimal
			if inv, ok := byRoomDate[rt.ID][key]; ok {
				netRate, expB2B, allot, booked, isClosed = inv.Price, inv.B2BPrice, inv.PlatformAllotment, inv.BookedAllotment, inv.IsClosed
			}
			rem := max(allot-booked, 0)
			if isClosed {
				closed, rem = true, 0
				if closedDate == "" {
					closedDate = key
				}
			} else if rem < roomsNeeded && soldOutDate == "" {
				soldOutDate = key
			}
			if minRem == -1 || rem < minRem {
				minRem = rem
			}
			b2b := s.pricing.ComputeB2BRate(netRate, expB2B, rt.B2BMarkupPercent, agentOverride)
			totalB2B = totalB2B.Add(b2b.Mul(roomsDec))
			nq = append(nq, NightQuote{
				Date: key, NetRate: netRate, B2BRate: b2b,
				PlatformAllotment: allot, BookedAllotment: booked,
				RemainingAllotment: rem, IsClosed: isClosed,
			})
		}
		if minRem < 0 {
			minRem = 0
		}
		avail, reason := !isPastCheckIn && !closed && minRem >= roomsNeeded, ""
		if isPastCheckIn {
			avail = false
			reason = fmt.Sprintf("Check-in date (%s) is in the past. Please choose today (%s) or a future date.", checkIn.String(), today.String())
		} else if closed {
			reason = fmt.Sprintf("Hotel has stop-sell / closed bookings on %s.", closedDate)
		} else if minRem == 0 {
			reason = fmt.Sprintf("No purchased allotment left on %s (0 rooms available).", soldOutDate)
		} else if minRem < roomsNeeded {
			reason = fmt.Sprintf("Only %d room(s) remaining on %s, but you requested %d rooms.", minRem, soldOutDate, roomsNeeded)
		} else if guestsCount > rt.MaxOccupancy*roomsNeeded {
			avail = false
			reason = fmt.Sprintf("Exceeds occupancy limit: %d room(s) hold at most %d guests (%d/room).", roomsNeeded, rt.MaxOccupancy*roomsNeeded, rt.MaxOccupancy)
		}
		mode := rt.BookingMode
		if mode == "" {
			mode = models.BookingModeInstant
		}
		quotes = append(quotes, RoomStayQuote{
			RoomTypeID: rt.ID, Name: rt.Name, Description: rt.Description,
			MaxOccupancy: rt.MaxOccupancy, Currency: rt.Currency, BookingMode: mode,
			RemainingAllotment: minRem, IsAvailable: avail, UnavailableReason: reason,
			AvgNightlyB2BRate: totalB2B.Div(roomsDec.Mul(nightsDec), 2),
			TotalB2BPrice:     totalB2B.Round(2),
			Nights:            nq,
		})
	}
	return quotes, nil
}
