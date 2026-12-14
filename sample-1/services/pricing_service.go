package services

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

var hundred = numeric.MustParse("100")

// PricingService centralizes exact-decimal B2B & agent markup calculations and stay-date rules.
type PricingService struct{}

func NewPricingService() *PricingService { return &PricingService{} }

// ComputeB2BRate computes the final live B2B rate:
// 1. Base B2B = explicit purchased b2b_price when present, otherwise netRate * (1 + roomMarkup/100).
// 2. If agentOverride > 0, adds the travel agency markup % on top of Base B2B.
func (PricingService) ComputeB2BRate(
	netRate numeric.Decimal,
	explicitB2B *numeric.Decimal,
	roomMarkup numeric.Decimal,
	agentOverride *numeric.Decimal,
) numeric.Decimal {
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

func (PricingService) DefaultStayDates() (date.Date, date.Date) {
	t := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1)
	ci := date.Of(t)
	return ci, ci.AddDays(2)
}

func (p PricingService) ParseStayDates(checkInStr, checkOutStr string) (date.Date, date.Date, int, string) {
	if checkInStr == "" && checkOutStr == "" {
		ci, co := p.DefaultStayDates()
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
