package agentapi

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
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

var hundred = numeric.MustParse("100")

// ComputeB2BRate returns TripFactory's B2B selling price for travel agents.
// 1. Starts from the live purchased b2b_price when set, otherwise netRate * (1 + roomMarkup/100).
// 2. If the agent profile has a positive agent markup %, adds it on top of the B2B rate so
//    per-agent markups apply consistently across both live purchased dates and calendar quotes.
func ComputeB2BRate(netRate numeric.Decimal, explicitB2B *numeric.Decimal, roomMarkup numeric.Decimal, agentOverride *numeric.Decimal) numeric.Decimal {
	var baseB2B numeric.Decimal
	if explicitB2B != nil && explicitB2B.Sign() > 0 {
		baseB2B = explicitB2B.Round(2)
	} else {
		factor := numeric.MustParse("1").Add(roomMarkup.Div(hundred, 6))
		baseB2B = netRate.Mul(factor).Round(2)
	}
	if agentOverride != nil && agentOverride.Sign() > 0 {
		agentFactor := numeric.MustParse("1").Add(agentOverride.Div(hundred, 6))
		return baseB2B.Mul(agentFactor).Round(2)
	}
	return baseB2B
}

func DefaultStayDates() (date.Date, date.Date) {
	t := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1)
	ci := date.Of(t)
	return ci, ci.AddDays(2)
}

func ParseStayDates(checkInStr, checkOutStr string) (date.Date, date.Date, int, string) {
	if checkInStr == "" && checkOutStr == "" {
		ci, co := DefaultStayDates()
		return ci, co, ci.DaysUntil(co), ""
	}
	if checkInStr == "" || checkOutStr == "" {
		return date.Date{}, date.Date{}, 0, "Both check_in and check_out dates are required."
	}
	ci, err := date.Parse(checkInStr)
	if err != nil {
		return date.Date{}, date.Date{}, 0, "Invalid check_in date (expected YYYY-MM-DD)."
	}
	co, err := date.Parse(checkOutStr)
	if err != nil {
		return date.Date{}, date.Date{}, 0, "Invalid check_out date (expected YYYY-MM-DD)."
	}
	nights := ci.DaysUntil(co)
	if nights < 1 {
		return date.Date{}, date.Date{}, 0, "check_out must be after check_in."
	}
	if nights > 30 {
		return date.Date{}, date.Date{}, 0, "Maximum stay per B2B booking is 30 nights."
	}
	return ci, co, nights, ""
}

func LoadAgentProfile(ctx context.Context, userID int64) (*models.AgentProfile, error) {
	p, err := model.Query[models.AgentProfile]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}
