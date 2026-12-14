package services

import (
	"context"

	"go.laravel.com/numeric"

	"app/models"
	"app/repositories"
)

const maxInventoryRangeDays = 366

type RoomService struct {
	tx    repositories.TxRunner
	rooms repositories.RoomRepository
}

func NewRoomService(tx repositories.TxRunner, rooms repositories.RoomRepository) *RoomService {
	return &RoomService{tx: tx, rooms: rooms}
}

func (s *RoomService) ListRoomTypes(ctx context.Context, hotelID int64) ([]models.RoomType, error) {
	return s.rooms.ListRoomTypes(ctx, hotelID)
}

func (s *RoomService) FindRoomType(ctx context.Context, hotelID, rtID int64) (*models.RoomType, error) {
	rt, err := s.rooms.FindRoomType(ctx, hotelID, rtID)
	if err != nil || rt == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	return rt, nil
}

func (s *RoomService) CreateRoomType(ctx context.Context, rt models.RoomType) (*models.RoomType, error) {
	if rt.BasePrice.Sign() <= 0 {
		return nil, &ValidationError{Field: "base_price", Message: "The base_price field must be greater than 0."}
	}
	if rt.BasePrice.Scale() > 2 {
		return nil, &ValidationError{Field: "base_price", Message: "The base_price field must have at most 2 decimal places."}
	}
	if rt.DefaultPlatformAllotment > rt.TotalRooms {
		return nil, &ValidationError{Field: "default_platform_allotment", Message: "Platform allotment cannot exceed total_rooms."}
	}
	if rt.Currency == "" {
		rt.Currency = "INR"
	}
	if rt.BookingMode == "" {
		rt.BookingMode = models.BookingModeInstant
	}
	if rt.BookingMode != models.BookingModeInstant && rt.BookingMode != models.BookingModeApprovalRequired {
		return nil, &ValidationError{Field: "booking_mode", Message: "Booking mode must be 'instant' or 'approval_required'."}
	}
	dup, err := s.rooms.CreateRoomType(ctx, &rt)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, &ValidationError{Field: "name", Message: "A room type with this name already exists for this hotel."}
	}
	return &rt, nil
}

func (s *RoomService) UpdateRoomType(ctx context.Context, rt *models.RoomType, vals map[string]any, newPrice *numeric.Decimal, newTotal, newAllot *int, newMode *string) error {
	if newPrice != nil {
		if newPrice.Sign() <= 0 {
			return &ValidationError{Field: "base_price", Message: "The base_price field must be greater than 0."}
		}
		if newPrice.Scale() > 2 {
			return &ValidationError{Field: "base_price", Message: "The base_price field must have at most 2 decimal places."}
		}
	}
	effTotal, effAllot := rt.TotalRooms, rt.DefaultPlatformAllotment
	if newTotal != nil {
		effTotal = *newTotal
	}
	if newAllot != nil {
		effAllot = *newAllot
	}
	if effAllot > effTotal {
		return &ValidationError{Field: "default_platform_allotment", Message: "Platform allotment cannot exceed total_rooms."}
	}
	if newMode != nil && *newMode != models.BookingModeInstant && *newMode != models.BookingModeApprovalRequired {
		return &ValidationError{Field: "booking_mode", Message: "Booking mode must be 'instant' or 'approval_required'."}
	}
	dup, err := s.rooms.UpdateRoomType(ctx, rt, vals)
	if err != nil {
		return err
	}
	if dup {
		return &ValidationError{Field: "name", Message: "A room type with this name already exists for this hotel."}
	}
	return nil
}

func (s *RoomService) DeleteRoomType(ctx context.Context, rt *models.RoomType) error {
	return s.rooms.DeleteRoomType(ctx, rt)
}

func (s *RoomService) UpdateBookingMode(ctx context.Context, rt *models.RoomType, mode string) (string, error) {
	if mode != models.BookingModeInstant && mode != models.BookingModeApprovalRequired {
		return "", &ValidationError{Field: "booking_mode", Message: "Booking mode must be 'instant' or 'approval_required'."}
	}
	oldMode := rt.BookingMode
	if err := s.rooms.UpdateRoomBookingMode(ctx, rt.ID, mode); err != nil {
		return "", err
	}
	rt.BookingMode = mode
	return oldMode, nil
}
