package services

import (
	"context"

	"app/models"
	"app/repositories"
)

type UpdateHotelPivots struct {
	SetHotelTypes     bool
	HotelTypeIDs      []int64
	SetTravellerTypes bool
	TravellerTypeIDs  []int64
	SetAmenities      bool
	AmenityIDs        []int64
	SetNearby         bool
	NearbyPlaces      []repositories.NearbyPlaceRecord
}

func (s *HotelService) UpdateHotel(ctx context.Context, hotel *models.Hotel, vals map[string]any, pivots UpdateHotelPivots) error {
	return s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.hotels.UpdateHotelFields(txCtx, hotel, vals); err != nil {
			return err
		}
		if pivots.SetHotelTypes {
			if err := s.hotels.SyncPivotIDs(txCtx, "hotel_hotel_types", "hotel_type_id", hotel.ID, pivots.HotelTypeIDs); err != nil {
				return err
			}
		}
		if pivots.SetTravellerTypes {
			if err := s.hotels.SyncPivotIDs(txCtx, "hotel_traveller_types", "traveller_type_id", hotel.ID, pivots.TravellerTypeIDs); err != nil {
				return err
			}
		}
		if pivots.SetAmenities {
			if err := s.hotels.SyncPivotIDs(txCtx, "hotel_amenities", "amenity_id", hotel.ID, pivots.AmenityIDs); err != nil {
				return err
			}
		}
		if pivots.SetNearby {
			if err := s.hotels.SyncNearbyPlaces(txCtx, hotel.ID, pivots.NearbyPlaces); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *HotelService) DeleteHotel(ctx context.Context, hotel *models.Hotel) error {
	return s.hotels.DeleteHotel(ctx, hotel)
}

func (s *HotelService) SetFeaturedImage(ctx context.Context, hotel *models.Hotel, url *string) error {
	var val any = nil
	if url != nil {
		val = *url
	}
	return s.hotels.UpdateHotelFields(ctx, hotel, map[string]any{"featured_image_url": val})
}

func (s *HotelService) AddGalleryImage(ctx context.Context, hotel *models.Hotel, url string) (*models.HotelImage, error) {
	nextOrder, err := s.hotels.NextGalleryOrder(ctx, hotel.ID)
	if err != nil {
		return nil, err
	}
	img := models.HotelImage{HotelID: hotel.ID, ImageURL: url, SortOrder: nextOrder}
	if err := s.hotels.CreateHotelImage(ctx, &img); err != nil {
		return nil, err
	}
	if hotel.FeaturedImageURL == nil || *hotel.FeaturedImageURL == "" {
		_ = s.hotels.UpdateHotelFields(ctx, hotel, map[string]any{"featured_image_url": img.ImageURL})
	}
	return &img, nil
}

func (s *HotelService) ReorderGallery(ctx context.Context, hotel *models.Hotel, ids []int64) ([]models.HotelImage, error) {
	if err := s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		return s.hotels.ReorderHotelImages(txCtx, hotel.ID, ids)
	}); err != nil {
		return nil, err
	}
	return s.hotels.ListHotelImages(ctx, hotel.ID)
}

func (s *HotelService) DeleteGalleryImage(ctx context.Context, hotel *models.Hotel, imageID int64) (string, error) {
	img, err := s.hotels.FindHotelImage(ctx, hotel.ID, imageID)
	if err != nil || img == nil {
		if err == nil {
			err = ErrNotFound
		}
		return "", err
	}
	deletedURL := img.ImageURL
	if err := s.hotels.DeleteHotelImage(ctx, img); err != nil {
		return "", err
	}
	if hotel.FeaturedImageURL != nil && *hotel.FeaturedImageURL == deletedURL {
		nextImg, err := s.hotels.FindFirstImage(ctx, hotel.ID)
		if err == nil && nextImg != nil {
			_ = s.hotels.UpdateHotelFields(ctx, hotel, map[string]any{"featured_image_url": nextImg.ImageURL})
		} else {
			_ = s.hotels.UpdateHotelFields(ctx, hotel, map[string]any{"featured_image_url": nil})
		}
	}
	return deletedURL, nil
}
