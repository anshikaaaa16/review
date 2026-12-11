package hotels

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/policies"
	"app/rbac"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	role, err := rbac.UserRole(r, user)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Hotel]().OrderBy("id")
	var selectedHotelierID *int64

	if models.IsAdminRole(role) {
		restricted, allowedHotelIDs, err := rbac.AdminHotelScope(r, user)
		if err != nil {
			return web.Fail(err)
		}
		filters, err := r.Query[HotelFilters]()
		if err != nil {
			return web.Fail(err)
		}
		if filters.HotelierID != nil {
			selectedHotelierID = filters.HotelierID
			query = query.WhereEq("hotelier_id", *filters.HotelierID)
		}
		if restricted {
			if len(allowedHotelIDs) == 0 {
				query = query.WhereEq("id", -1)
			} else {
				query = query.WhereIn("id", allowedHotelIDs)
			}
		}
	} else {
		query = query.WhereEq("hotelier_id", user.ID)
	}

	list, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if wantsJSON(r) {
		return web.JSON(map[string]any{
			"hotels": list,
		})
	}

	hoteliers := []models.User{}
	if models.IsAdminRole(role) {
		hotelierRoleID, err := rbac.RoleIDByName(r, models.RoleHotelier)
		if err != nil {
			return web.Fail(err)
		}
		restrictedHoteliers, allowedHotelierIDs, err := rbac.AllowedHotelierIDs(r, user)
		if err != nil {
			return web.Fail(err)
		}
		hq := model.Query[models.User]().WhereEq("role_id", hotelierRoleID).OrderBy("name")
		if restrictedHoteliers {
			if len(allowedHotelierIDs) == 0 {
				hq = hq.WhereEq("id", -1)
			} else {
				hq = hq.WhereIn("id", allowedHotelierIDs)
			}
		}
		hoteliers, err = hq.Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	hotelStats := map[string]map[string]any{}
	if len(list) > 0 {
		imgs, err := model.Query[models.HotelImage]().
			WhereIn("hotel_id", model.Keys(list)).
			OrderBy("sort_order").
			OrderBy("id").
			Get(r)
		if err == nil {
			firstImg := map[int64]string{}
			for _, im := range imgs {
				if _, exists := firstImg[im.HotelID]; !exists {
					firstImg[im.HotelID] = im.ImageURL
				}
			}
			for i := range list {
				if list[i].FeaturedImageURL == nil || *list[i].FeaturedImageURL == "" {
					if u, ok := firstImg[list[i].ID]; ok {
						copyURL := u
						list[i].FeaturedImageURL = &copyURL
					}
				}
			}
		}

		rts, err := model.Query[models.RoomType]().
			WhereIn("hotel_id", model.Keys(list)).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		type statAcc struct {
			roomTypes int
			allotment int
			minPrice  *float64
			minStr    string
			currency  string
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
					acc.minPrice = &v
					acc.minStr = rt.BasePrice.String()
					acc.currency = rt.Currency
				}
			}
		}
		for hid, acc := range byHotel {
			var mp any
			if acc.minPrice != nil {
				mp = acc.minStr
			}
			hotelStats[strconv.FormatInt(hid, 10)] = map[string]any{
				"room_types":      acc.roomTypes,
				"total_allotment": acc.allotment,
				"min_price":       mp,
				"currency":        acc.currency,
			}
		}
	}

	return inertia.Render("Hotels/Index", inertia.Props{
		"hotels":             list,
		"hoteliers":          hoteliers,
		"selectedHotelierId": selectedHotelierID,
		"hotelStats":         hotelStats,
	})
}

func Show(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	role, err := rbac.UserRole(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	isAdmin := models.IsAdminRole(role)

	profile, err := loadHotelProfile(r, hotel.ID, isAdmin)
	if err != nil {
		return web.Fail(err)
	}

	if wantsJSON(r) {
		resp := map[string]any{
			"hotel":              hotel,
			"hotel_type_ids":     profile.HotelTypeIDs,
			"traveller_type_ids": profile.TravellerTypeIDs,
			"amenity_ids":        profile.AmenityIDs,
			"badge_ids":          profile.BadgeIDs,
			"images":             profile.Images,
			"nearby_places":      profile.NearbyPlaces,
		}
		if isAdmin {
			resp["supplier_detail"] = profile.SupplierDetail
		}
		return web.JSON(resp)
	}

	roomTypes, err := model.Query[models.RoomType]().
		WhereEq("hotel_id", hotel.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	inventories := []models.RoomInventory{}
	if len(roomTypes) > 0 {
		inventories, err = model.Query[models.RoomInventory]().
			WhereIn("room_type_id", model.Keys(roomTypes)).
			OrderBy("date").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	owner, err := model.Find[models.User](r, hotel.HotelierID)
	if err != nil {
		return web.Fail(err)
	}

	canManage, err := auth.Can(r, policies.UpdateHotel(&hotel))
	if err != nil {
		return web.Fail(err)
	}

	canDelete, err := auth.Can(r, policies.DeleteHotel(&hotel))
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"hotel":            hotel,
		"owner":            owner,
		"roomTypes":        roomTypes,
		"inventories":      inventories,
		"canManage":        canManage,
		"canDelete":        canDelete,
		"hotelTypeIds":     profile.HotelTypeIDs,
		"travellerTypeIds": profile.TravellerTypeIDs,
		"amenityIds":       profile.AmenityIDs,
		"badgeIds":         profile.BadgeIDs,
		"images":           profile.Images,
		"nearbyPlaces":     profile.NearbyPlaces,
		"masterData":       profile.MasterData,
	}
	if isAdmin {
		props["supplierDetail"] = profile.SupplierDetail
	}

	return inertia.Render("Hotels/Show", props)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	role, err := rbac.UserRole(r, user)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreHotel]()
	if err != nil {
		return web.Fail(err)
	}

	hotelierID := user.ID
	if models.IsAdminRole(role) {
		if form.HotelierID == nil {
			return web.Invalid("hotelier_id", "The hotelier_id field is required when onboarding a hotel as admin.")
		}

		hotelierRoleID, err := rbac.RoleIDByName(r, models.RoleHotelier)
		if err != nil {
			return web.Fail(err)
		}

		exists, err := model.Query[models.User]().
			WhereEq("id", *form.HotelierID).
			WhereEq("role_id", hotelierRoleID).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			return web.Invalid("hotelier_id", "The selected hotelier is invalid.")
		}
		if ok, err := rbac.CanAdminAccessHotelier(r, user, *form.HotelierID); err != nil {
			return web.Fail(err)
		} else if !ok {
			return web.Abort(http.StatusNotFound)
		}

		hotelierID = *form.HotelierID
	}

	isActive := true
	if form.IsActive != nil {
		isActive = *form.IsActive
	}

	hotel := models.Hotel{
		HotelierID:     hotelierID,
		Name:           form.Name,
		Description:    form.Description,
		Destination:    form.Destination,
		Locality:       form.Locality,
		Address:        form.Address,
		City:           form.City,
		State:          form.State,
		Country:        form.Country,
		PostalCode:     form.PostalCode,
		Phone:          form.Phone,
		Email:          form.Email,
		Website:        form.Website,
		StarRating:     form.StarRating,
		IsActive:       isActive,
		MinBookingDays: 1,
	}
	if err := model.Create(r, &hotel); err != nil {
		return web.Fail(err)
	}

	// Auto-assign newly onboarded hotel to the scoped Admin who created it (or who owns the hotelier).
	if role == models.RoleAdmin {
		if restricted, _, err := rbac.AdminHotelScope(r, user); err == nil && restricted {
			_ = rbac.AssignHotelToAdmin(r, user.ID, hotel.ID)
		}
	} else if role == models.RoleHotelier {
		if creatorAdminID, ok, err := rbac.HotelierCreatorAdminID(r, user.ID); err == nil && ok {
			_ = rbac.AssignHotelToAdmin(r, creatorAdminID, hotel.ID)
		}
	}

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(hotel.ID),
		HotelName:  audit.StrPtr(hotel.Name),
		EntityType: "hotel",
		EntityID:   audit.Int64Ptr(hotel.ID),
		Action:     "hotel.created",
		Summary:    "Created hotel \"" + hotel.Name + "\" in " + hotel.City + ", " + hotel.Country,
		NewValues:  map[string]any{"name": hotel.Name, "city": hotel.City, "country": hotel.Country, "is_active": hotel.IsActive},
	})

	if wantsJSON(r) {
		return web.Created(map[string]any{
			"hotel": hotel,
		})
	}

	inertia.Flash(r, "success", "Hotel onboarded successfully.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func Update(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateHotel]()
	if err != nil {
		return web.Fail(err)
	}

	// Hoteliers cannot modify Admin-only curation or internal supplier fields.
	if form.IsFeatured.Present || form.BadgeIDs.Present || form.SupplierName.Present {
		return web.Abort(http.StatusForbidden)
	}

	if lat, ok := form.Latitude.Get(); ok && lat != nil {
		if lat.Cmp(numeric.FromInt(-90)) < 0 || lat.Cmp(numeric.FromInt(90)) > 0 {
			return web.Invalid("latitude", "Latitude must be between -90 and 90.")
		}
	}
	if lng, ok := form.Longitude.Get(); ok && lng != nil {
		if lng.Cmp(numeric.FromInt(-180)) < 0 || lng.Cmp(numeric.FromInt(180)) > 0 {
			return web.Invalid("longitude", "Longitude must be between -180 and 180.")
		}
	}

	beforeSnap := map[string]any{
		"name": hotel.Name, "city": hotel.City, "address": hotel.Address,
		"phone": hotel.Phone, "email": hotel.Email, "is_active": hotel.IsActive,
		"star_rating": hotel.StarRating, "check_in_time": hotel.CheckInTime, "check_out_time": hotel.CheckOutTime,
	}

	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &hotel, db.Values{
			"name":                 form.Name,
			"description":          form.Description,
			"star_rating":          form.StarRating,
			"is_active":            form.IsActive,
			"featured_image_url":   form.FeaturedImageURL,
			"video_url":            form.VideoURL,
			"destination":          form.Destination,
			"city":                 form.City,
			"locality":             form.Locality,
			"address":              form.Address,
			"state":                form.State,
			"country":              form.Country,
			"postal_code":          form.PostalCode,
			"latitude":             form.Latitude,
			"longitude":            form.Longitude,
			"google_maps_url":      form.GoogleMapsURL,
			"distance_airport":     form.DistanceAirport,
			"distance_city_center": form.DistanceCityCenter,
			"check_in_time":        form.CheckInTime,
			"check_out_time":       form.CheckOutTime,
			"early_check_in_policy": form.EarlyCheckInPolicy,
			"late_check_out_policy": form.LateCheckOutPolicy,
			"min_booking_days":     form.MinBookingDays,
			"booking_cutoff_days":  form.BookingCutoffDays,
			"general_policies":     form.GeneralPolicies,
			"child_policy":         form.ChildPolicy,
			"phone":                form.Phone,
			"email":                form.Email,
			"website":              form.Website,
		}); err != nil {
			return err
		}

		if ids, ok := form.HotelTypeIDs.Get(); ok {
			if err := syncPivotIDs(ctx, "hotel_hotel_types", "hotel_type_id", hotel.ID, ids); err != nil {
				return err
			}
		}
		if ids, ok := form.TravellerTypeIDs.Get(); ok {
			if err := syncPivotIDs(ctx, "hotel_traveller_types", "traveller_type_id", hotel.ID, ids); err != nil {
				return err
			}
		}
		if ids, ok := form.AmenityIDs.Get(); ok {
			if err := syncPivotIDs(ctx, "hotel_amenities", "amenity_id", hotel.ID, ids); err != nil {
				return err
			}
		}
		if places, ok := form.NearbyPlaces.Get(); ok {
			if err := syncNearbyPlaces(ctx, hotel.ID, places); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID:    audit.Int64Ptr(hotel.ID),
		HotelName:  audit.StrPtr(hotel.Name),
		EntityType: "hotel",
		EntityID:   audit.Int64Ptr(hotel.ID),
		Action:     "hotel.updated",
		Summary:    "Updated hotel profile for \"" + hotel.Name + "\"",
		OldValues:  beforeSnap,
		NewValues: map[string]any{
			"name": hotel.Name, "city": hotel.City, "address": hotel.Address,
			"phone": hotel.Phone, "email": hotel.Email, "is_active": hotel.IsActive,
			"star_rating": hotel.StarRating, "check_in_time": hotel.CheckInTime, "check_out_time": hotel.CheckOutTime,
		},
	})

	if wantsJSON(r) {
		profile, err := loadHotelProfile(r, hotel.ID, false)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{
			"hotel":              hotel,
			"hotel_type_ids":     profile.HotelTypeIDs,
			"traveller_type_ids": profile.TravellerTypeIDs,
			"amenity_ids":        profile.AmenityIDs,
			"badge_ids":          profile.BadgeIDs,
			"images":             profile.Images,
			"nearby_places":      profile.NearbyPlaces,
		})
	}

	inertia.Flash(r, "success", "Hotel profile saved.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func Destroy(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	deletedName := hotel.Name
	deletedID := hotel.ID
	if err := model.Delete(r, &hotel); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelName:  audit.StrPtr(deletedName),
		EntityType: "hotel",
		EntityID:   audit.Int64Ptr(deletedID),
		Action:     "hotel.deleted",
		Summary:    "Deleted hotel \"" + deletedName + "\"",
		OldValues:  map[string]any{"id": deletedID, "name": deletedName, "city": hotel.City},
	})

	if wantsJSON(r) {
		return web.NoContent()
	}

	inertia.Flash(r, "success", "Hotel deleted.")

	return web.Redirect("/hotels")
}

func wantsJSON(r *web.Request) bool {
	return r.WantsJSON() && r.Header.Get("X-Inertia") == ""
}

