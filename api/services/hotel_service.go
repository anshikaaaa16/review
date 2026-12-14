package services

import (
	"context"
	"strconv"

	"app/models"
	"app/rbac"
	"app/repositories"
)

type HotelService struct {
	tx     repositories.TxRunner
	hotels repositories.HotelRepository
	users  repositories.UserRepository
}

func NewHotelService(tx repositories.TxRunner, hotels repositories.HotelRepository, users repositories.UserRepository) *HotelService {
	return &HotelService{tx: tx, hotels: hotels, users: users}
}

func (s *HotelService) FindHotel(ctx context.Context, id int64) (*models.Hotel, error) {
	h, err := s.hotels.FindHotel(ctx, id)
	if err != nil || h == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	return h, nil
}

func (s *HotelService) ListHotels(ctx context.Context, user *models.User, filterHotelierID *int64, includeUI bool) ([]models.Hotel, []models.User, map[string]map[string]any, error) {
	isAdmin, err := rbac.HasPortalAccess(ctx, user, "admin")
	if err != nil {
		return nil, nil, nil, err
	}
	var restricted bool
	var allowedIDs []int64
	if isAdmin {
		restricted, allowedIDs, err = rbac.AdminHotelScope(ctx, user)
		if err != nil {
			return nil, nil, nil, err
		}
	}
	list, err := s.hotels.ListHotels(ctx, isAdmin, restricted, allowedIDs, filterHotelierID, user.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	if !includeUI {
		return list, nil, nil, nil
	}
	hoteliers := []models.User{}
	if isAdmin {
		hRoleID, err := rbac.RoleIDByName(ctx, "hotelier")
		if err != nil {
			return nil, nil, nil, err
		}
		restH, allowHIDs, err := rbac.AllowedHotelierIDs(ctx, user)
		if err != nil {
			return nil, nil, nil, err
		}
		hoteliers, err = s.users.ListHoteliers(ctx, hRoleID, restH, allowHIDs)
		if err != nil {
			return nil, nil, nil, err
		}
	}
	stats := map[string]map[string]any{}
	if len(list) > 0 {
		ids := make([]int64, len(list))
		for i, h := range list {
			ids[i] = h.ID
		}
		if imgs, err := s.hotels.ListHotelImagesForHotels(ctx, ids); err == nil {
			firstImg := map[int64]string{}
			for _, im := range imgs {
				if _, ok := firstImg[im.HotelID]; !ok {
					firstImg[im.HotelID] = im.ImageURL
				}
			}
			for i := range list {
				if list[i].FeaturedImageURL == nil || *list[i].FeaturedImageURL == "" {
					if u, ok := firstImg[list[i].ID]; ok {
						cp := u
						list[i].FeaturedImageURL = &cp
					}
				}
			}
		}
		rts, err := s.hotels.ListRoomTypesForHotels(ctx, ids)
		if err != nil {
			return nil, nil, nil, err
		}
		type statAcc struct {
			roomTypes, allotment int
			minPrice             *float64
			minStr, currency     string
		}
		byHotel := map[int64]*statAcc{}
		for _, rt := range rts {
			acc := byHotel[rt.HotelID]
			if acc == nil {
				acc = &statAcc{}
				byHotel[rt.HotelID] = acc
			}
			acc.roomTypes++
			acc.allotment += rt.DefaultPlatformAllotment
			if p, err := strconv.ParseFloat(rt.BasePrice.String(), 64); err == nil && p > 0 {
				if acc.minPrice == nil || p < *acc.minPrice {
					v := p
					acc.minPrice, acc.minStr, acc.currency = &v, rt.BasePrice.String(), rt.Currency
				}
			}
		}
		for hid, acc := range byHotel {
			var mp any
			if acc.minPrice != nil {
				mp = acc.minStr
			}
			stats[strconv.FormatInt(hid, 10)] = map[string]any{
				"room_types": acc.roomTypes, "total_allotment": acc.allotment, "min_price": mp, "currency": acc.currency,
			}
		}
	}
	return list, hoteliers, stats, nil
}

func (s *HotelService) LoadHotelDetails(ctx context.Context, hotel *models.Hotel, isAdmin, includeUI bool) (repositories.HotelProfileData, []models.RoomType, []models.RoomInventory, *models.User, error) {
	profile, err := s.hotels.LoadHotelProfile(ctx, hotel.ID, isAdmin)
	if err != nil || !includeUI {
		return profile, nil, nil, nil, err
	}
	rts, err := s.hotels.ListRoomTypesForHotel(ctx, hotel.ID)
	if err != nil {
		return profile, nil, nil, nil, err
	}
	invs := []models.RoomInventory{}
	if len(rts) > 0 {
		rtIDs := make([]int64, len(rts))
		for i, rt := range rts {
			rtIDs[i] = rt.ID
		}
		invs, err = s.hotels.ListInventoriesForRoomTypeIDs(ctx, rtIDs)
		if err != nil {
			return profile, nil, nil, nil, err
		}
	}
	owner, err := s.hotels.FindUser(ctx, hotel.HotelierID)
	return profile, rts, invs, owner, err
}

func (s *HotelService) CreateHotel(ctx context.Context, actor *models.User, hotelierIDInput *int64, h models.Hotel) (*models.Hotel, error) {
	isAdmin, err := rbac.HasPortalAccess(ctx, actor, "admin")
	if err != nil {
		return nil, err
	}
	portal, _ := rbac.PortalAccess(ctx, actor)
	hotelierID := actor.ID
	if isAdmin {
		if hotelierIDInput == nil {
			return nil, &ValidationError{Field: "hotelier_id", Message: "The hotelier_id field is required when onboarding a hotel as admin."}
		}
		hRoleID, err := rbac.RoleIDByName(ctx, "hotelier")
		if err != nil {
			return nil, err
		}
		exists, err := s.hotels.UserHasRole(ctx, *hotelierIDInput, hRoleID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, &ValidationError{Field: "hotelier_id", Message: "The selected hotelier is invalid."}
		}
		if ok, err := rbac.CanAdminAccessHotelier(ctx, actor, *hotelierIDInput); err != nil {
			return nil, err
		} else if !ok {
			return nil, ErrNotFound
		}
		hotelierID = *hotelierIDInput
	}
	h.HotelierID = hotelierID
	if h.MinBookingDays == 0 {
		h.MinBookingDays = 1
	}
	if err := s.hotels.CreateHotel(ctx, &h); err != nil {
		return nil, err
	}
	if portal == "admin" {
		if restricted, _, err := rbac.AdminHotelScope(ctx, actor); err == nil && restricted {
			_ = rbac.AssignHotelToAdmin(ctx, actor.ID, h.ID)
		}
	} else if portal == "hotelier" {
		if creatorID, ok, err := rbac.HotelierCreatorAdminID(ctx, actor.ID); err == nil && ok {
			_ = rbac.AssignHotelToAdmin(ctx, creatorID, h.ID)
		}
	}
	return &h, nil
}
