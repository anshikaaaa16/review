package services

import (
	"context"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/repositories"
)

const maxInventoryRangeDays = 366

type RoomInventoryService struct {
	tx    repositories.TxRunner
	rooms repositories.RoomRepository
}

func NewRoomInventoryService(tx repositories.TxRunner, rooms repositories.RoomRepository) *RoomInventoryService {
	return &RoomInventoryService{tx: tx, rooms: rooms}
}

type UpsertInventoryInput struct {
	StartDate         date.Date
	EndDate           *date.Date
	AvailableRooms    int
	PlatformAllotment int
	Price             numeric.Decimal
	IsClosed          bool
}

func (s *RoomInventoryService) List(ctx context.Context, rtID int64, from, to *date.Date) ([]models.RoomInventory, error) {
	return s.rooms.ListRoomInventories(ctx, rtID, from, to)
}

func (s *RoomInventoryService) Upsert(ctx context.Context, rt *models.RoomType, in UpsertInventoryInput) ([]models.RoomInventory, []models.RoomInventory, date.Date, error) {
	endDate := in.StartDate
	if in.EndDate != nil {
		endDate = *in.EndDate
	}
	if endDate.Before(in.StartDate) {
		return nil, nil, endDate, &ValidationError{Field: "end_date", Message: "The end_date must be on or after start_date."}
	}
	if in.StartDate.DaysUntil(endDate)+1 > maxInventoryRangeDays {
		return nil, nil, endDate, &ValidationError{Field: "end_date", Message: "You can update at most 366 days at a time."}
	}
	if in.AvailableRooms > rt.TotalRooms {
		return nil, nil, endDate, &ValidationError{Field: "available_rooms", Message: "Available rooms cannot exceed the room type's total_rooms."}
	}
	if in.PlatformAllotment > in.AvailableRooms {
		return nil, nil, endDate, &ValidationError{Field: "platform_allotment", Message: "Platform allotment cannot exceed available_rooms."}
	}
	if in.Price.Sign() <= 0 {
		return nil, nil, endDate, &ValidationError{Field: "price", Message: "The price field must be greater than 0."}
	}
	if in.Price.Scale() > 2 {
		return nil, nil, endDate, &ValidationError{Field: "price", Message: "The price field must have at most 2 decimal places."}
	}
	prevRows, _ := s.rooms.ListRoomInventories(ctx, rt.ID, &in.StartDate, &endDate)
	err := s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		for day := in.StartDate; !day.After(endDate); day = day.AddDays(1) {
			booked, err := s.rooms.LockBookedAllotment(txCtx, rt.ID, day)
			if err != nil {
				return err
			}
			if in.PlatformAllotment < booked {
				return &ValidationError{Field: "platform_allotment", Message: "Platform allotment cannot be lower than already booked B2B allotment (" + strconv.Itoa(booked) + " rooms on " + day.String() + ")."}
			}
			if err := s.rooms.UpsertDailyInventory(txCtx, rt.ID, day, in.AvailableRooms, in.PlatformAllotment, in.Price, rt.B2BMarkupPercent, in.IsClosed); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, endDate, err
	}
	entries, err := s.rooms.ListRoomInventories(ctx, rt.ID, &in.StartDate, &endDate)
	return prevRows, entries, endDate, err
}

func (s *RoomInventoryService) Delete(ctx context.Context, rtID, invID int64) (*models.RoomInventory, error) {
	entry, err := s.rooms.FindRoomInventory(ctx, rtID, invID)
	if err != nil || entry == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	if entry.BookedAllotment > 0 {
		return nil, &ValidationError{Field: "inventory", Message: "Cannot delete a date that has active B2B bookings against platform allotment."}
	}
	return entry, s.rooms.DeleteRoomInventory(ctx, entry)
}
