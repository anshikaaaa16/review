package repositories

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
)

// TxRunner runs a unit of work atomically inside a database transaction.
type TxRunner interface {
	WithinTx(ctx context.Context, fn func(txCtx context.Context) error) error
}

// AgentProfileRepository reads travel agency profiles.
type AgentProfileRepository interface {
	FindByUserID(ctx context.Context, userID int64) (*models.AgentProfile, error)
}

// HotelSupplyRepository reads active hotels, room types, and purchase eligibility.
type HotelSupplyRepository interface {
	FindActiveHotel(ctx context.Context, hotelID int64) (*models.Hotel, error)
	FindActiveRoomType(ctx context.Context, hotelID, roomTypeID int64) (*models.RoomType, error)
	HasActiveAllotmentPurchase(ctx context.Context, roomTypeID int64) (bool, error)
}

// InventoryRepository manages row-locked daily room inventory and allotment counts.
type InventoryRepository interface {
	LockByRoomTypeAndDate(ctx context.Context, roomTypeID int64, day date.Date) (*models.RoomInventory, error)
	IncrementBooked(ctx context.Context, inventoryID int64, rooms int) error
	DecrementBooked(ctx context.Context, roomTypeID int64, day date.Date, rooms int) error
	UpsertPurchasedDay(ctx context.Context, roomTypeID int64, day date.Date, availRooms, platformAllot int, netRate, b2bPrice numeric.Decimal) error
	SetPlatformAllotment(ctx context.Context, inventoryID int64, newAllotment int) error
}

// BookingRepository handles booking persistence and agent view queries.
type BookingRepository interface {
	Create(ctx context.Context, booking NewBookingRecord, nights []NewBookingNightRecord) (int64, error)
	FindByIDForAgent(ctx context.Context, bookingID, agentID int64) (*models.Booking, error)
	LockByID(ctx context.Context, bookingID int64) (*models.Booking, error)
	FindNights(ctx context.Context, bookingID int64) ([]models.BookingNight, error)
	MarkCancelled(ctx context.Context, bookingID int64, reason *string) error
	ListViewsForAgent(ctx context.Context, agentID int64) ([]AgentBookingView, error)
	FindViewForAgent(ctx context.Context, agentID, bookingID int64) (*AgentBookingView, error)
}

// AllotmentPurchaseRepository handles wholesale allotment purchase records.
type AllotmentPurchaseRepository interface {
	Create(ctx context.Context, rec NewAllotmentPurchaseRecord) (int64, error)
	LockByID(ctx context.Context, purchaseID int64) (*models.AllotmentPurchase, error)
	MarkStatus(ctx context.Context, purchaseID int64, status string) error
}

// BrandingRepository persists and loads platform white-label branding.
type BrandingRepository interface {
	Get(ctx context.Context) models.BrandConfig
	SaveIdentity(ctx context.Context, cfg models.BrandConfig, actorID *int64) (int64, error)
	SaveLogo(ctx context.Context, logoURL *string, actorID *int64) (int64, error)
	Reset(ctx context.Context, actorID *int64) (int64, error)
}
