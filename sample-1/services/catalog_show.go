package services

import "context"

func (s *CatalogService) ShowHotel(ctx context.Context, agentID, hotelID int64, checkInStr, checkOutStr string, rooms, guests int) (map[string]any, error) {
	hotel, err := s.catalog.FindActiveHotel(ctx, hotelID)
	if err != nil {
		return nil, err
	}
	if hotel == nil {
		return nil, ErrNotFound
	}
	hasPurchased, err := s.catalog.HasPurchasedFutureInventory(ctx, hotel.ID)
	if err != nil {
		return nil, err
	}
	if !hasPurchased {
		return nil, ErrNotFound
	}
	checkIn, checkOut, nights, dateErr := s.pricing.ParseStayDates(checkInStr, checkOutStr)
	if dateErr != "" {
		return nil, &ValidationError{Field: "check_in", Message: dateErr}
	}
	agentOverride, err := s.agentMarkupOverride(ctx, agentID)
	if err != nil {
		return nil, err
	}
	roomTypes, err := s.catalog.ListPurchasedRoomTypes(ctx, hotel.ID)
	if err != nil {
		return nil, err
	}
	quotes, err := s.QuoteRoomTypes(ctx, roomTypes, checkIn, checkOut, rooms, guests, agentOverride)
	if err != nil {
		return nil, err
	}
	gallery, err := s.catalog.ListHotelGallery(ctx, hotel.ID)
	if err != nil {
		return nil, err
	}
	if (hotel.FeaturedImageURL == nil || *hotel.FeaturedImageURL == "") && len(gallery) > 0 {
		u := gallery[0].ImageURL
		hotel.FeaturedImageURL = &u
	}
	nearby, err := s.catalog.ListHotelNearbyPlaces(ctx, hotel.ID)
	if err != nil {
		return nil, err
	}
	badges, hTypes, amenities, err := s.catalog.LoadHotelTaxonomies(ctx, hotel.ID)
	if err != nil {
		return nil, err
	}
	travellerTypes, err := s.catalog.LoadHotelTravellerTypes(ctx, hotel.ID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"search":          map[string]any{"check_in": checkIn.String(), "check_out": checkOut.String(), "nights": nights, "rooms": rooms, "guests": guests},
		"hotel":           hotel,
		"gallery":         gallery,
		"nearby_places":   nearby,
		"badges":          badges,
		"hotel_types":     hTypes,
		"amenities":       amenities,
		"traveller_types": travellerTypes,
		"room_quotes":     quotes,
	}, nil
}
