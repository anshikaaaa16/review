package hotels

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/policies"
	"app/rbac"
	"app/repositories"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	isAdmin, err := rbac.HasPortalAccess(r, user, "admin")
	if err != nil {
		return web.Fail(err)
	}
	var selectedHotelierID *int64
	if isAdmin {
		filters, err := r.Query[HotelFilters]()
		if err != nil {
			return web.Fail(err)
		}
		selectedHotelierID = filters.HotelierID
	}
	list, hoteliers, hotelStats, err := services.From(r).Hotels.ListHotels(r, user, selectedHotelierID, !wantsJSON(r))
	if err != nil {
		return web.Fail(err)
	}
	if wantsJSON(r) {
		return web.JSON(map[string]any{"hotels": list})
	}
	return inertia.Render("Hotels/Index", inertia.Props{
		"hotels": list, "hoteliers": hoteliers,
		"selectedHotelierId": selectedHotelierID, "hotelStats": hotelStats,
	})
}

func Show(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("hotel"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	hotel, err := services.From(r).Hotels.FindHotel(r, id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewHotel(hotel)); err != nil {
		return web.Fail(err)
	}
	isAdmin, err := rbac.HasPortalAccess(r, models.CurrentUser(r), "admin")
	if err != nil {
		return web.Fail(err)
	}
	profile, roomTypes, inventories, owner, err := services.From(r).Hotels.LoadHotelDetails(r, hotel, isAdmin, !wantsJSON(r))
	if err != nil {
		return web.Fail(err)
	}
	if wantsJSON(r) {
		resp := map[string]any{
			"hotel": hotel, "hotel_type_ids": profile.HotelTypeIDs, "traveller_type_ids": profile.TravellerTypeIDs,
			"amenity_ids": profile.AmenityIDs, "badge_ids": profile.BadgeIDs, "images": profile.Images, "nearby_places": profile.NearbyPlaces,
		}
		if isAdmin {
			resp["supplier_detail"] = profile.SupplierDetail
		}
		return web.JSON(resp)
	}
	canManage, err := auth.Can(r, policies.UpdateHotel(hotel))
	if err != nil {
		return web.Fail(err)
	}
	canDelete, err := auth.Can(r, policies.DeleteHotel(hotel))
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"hotel": hotel, "owner": owner, "roomTypes": roomTypes, "inventories": inventories,
		"canManage": canManage, "canDelete": canDelete, "hotelTypeIds": profile.HotelTypeIDs,
		"travellerTypeIds": profile.TravellerTypeIDs, "amenityIds": profile.AmenityIDs,
		"badgeIds": profile.BadgeIDs, "images": profile.Images, "nearbyPlaces": profile.NearbyPlaces, "masterData": profile.MasterData,
	}
	if isAdmin {
		props["supplierDetail"] = profile.SupplierDetail
	}
	return inertia.Render("Hotels/Show", props)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[StoreHotel]()
	if err != nil {
		return web.Fail(err)
	}
	isActive := true
	if form.IsActive != nil {
		isActive = *form.IsActive
	}
	hotel, err := services.From(r).Hotels.CreateHotel(r, user, form.HotelierID, models.Hotel{
		Name: form.Name, Description: form.Description, Destination: form.Destination, Locality: form.Locality,
		Address: form.Address, City: form.City, State: form.State, Country: form.Country, PostalCode: form.PostalCode,
		Phone: form.Phone, Email: form.Email, Website: form.Website, StarRating: form.StarRating, IsActive: isActive, MinBookingDays: 1,
	})
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "hotel", EntityID: audit.Int64Ptr(hotel.ID),
		Action: "hotel.created", Summary: "Created hotel \"" + hotel.Name + "\" in " + hotel.City + ", " + hotel.Country,
		NewValues: map[string]any{"name": hotel.Name, "city": hotel.City, "country": hotel.Country, "is_active": hotel.IsActive},
	})
	if wantsJSON(r) {
		return web.Created(map[string]any{"hotel": hotel})
	}
	inertia.Flash(r, "success", "Hotel onboarded successfully.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func Update(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("hotel"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	hotel, err := services.From(r).Hotels.FindHotel(r, id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateHotel(hotel)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateHotel]()
	if err != nil {
		return web.Fail(err)
	}
	if form.IsFeatured.Present || form.BadgeIDs.Present || form.SupplierName.Present {
		return web.Abort(http.StatusForbidden)
	}
	if lat, ok := form.Latitude.Get(); ok && lat != nil && (lat.Cmp(numeric.FromInt(-90)) < 0 || lat.Cmp(numeric.FromInt(90)) > 0) {
		return web.Invalid("latitude", "Latitude must be between -90 and 90.")
	}
	if lng, ok := form.Longitude.Get(); ok && lng != nil && (lng.Cmp(numeric.FromInt(-180)) < 0 || lng.Cmp(numeric.FromInt(180)) > 0) {
		return web.Invalid("longitude", "Longitude must be between -180 and 180.")
	}
	beforeSnap := map[string]any{
		"name": hotel.Name, "city": hotel.City, "address": hotel.Address, "phone": hotel.Phone,
		"email": hotel.Email, "is_active": hotel.IsActive, "star_rating": hotel.StarRating,
		"check_in_time": hotel.CheckInTime, "check_out_time": hotel.CheckOutTime,
	}
	pivots := services.UpdateHotelPivots{}
	if ids, ok := form.HotelTypeIDs.Get(); ok {
		pivots.SetHotelTypes, pivots.HotelTypeIDs = true, ids
	}
	if ids, ok := form.TravellerTypeIDs.Get(); ok {
		pivots.SetTravellerTypes, pivots.TravellerTypeIDs = true, ids
	}
	if ids, ok := form.AmenityIDs.Get(); ok {
		pivots.SetAmenities, pivots.AmenityIDs = true, ids
	}
	if places, ok := form.NearbyPlaces.Get(); ok {
		pivots.SetNearby = true
		for _, p := range places {
			pivots.NearbyPlaces = append(pivots.NearbyPlaces, repositories.NearbyPlaceRecord{Name: p.Name, DistanceText: p.DistanceText})
		}
	}
	if err := services.From(r).Hotels.UpdateHotel(r, hotel, map[string]any{
		"name": form.Name, "description": form.Description, "star_rating": form.StarRating, "is_active": form.IsActive,
		"featured_image_url": form.FeaturedImageURL, "video_url": form.VideoURL, "destination": form.Destination,
		"city": form.City, "locality": form.Locality, "address": form.Address, "state": form.State, "country": form.Country,
		"postal_code": form.PostalCode, "latitude": form.Latitude, "longitude": form.Longitude, "google_maps_url": form.GoogleMapsURL,
		"distance_airport": form.DistanceAirport, "distance_city_center": form.DistanceCityCenter, "check_in_time": form.CheckInTime,
		"check_out_time": form.CheckOutTime, "early_check_in_policy": form.EarlyCheckInPolicy, "late_check_out_policy": form.LateCheckOutPolicy,
		"min_booking_days": form.MinBookingDays, "booking_cutoff_days": form.BookingCutoffDays, "general_policies": form.GeneralPolicies,
		"child_policy": form.ChildPolicy, "phone": form.Phone, "email": form.Email, "website": form.Website,
	}, pivots); err != nil {
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "hotel", EntityID: audit.Int64Ptr(hotel.ID),
		Action: "hotel.updated", Summary: "Updated hotel profile for \"" + hotel.Name + "\"", OldValues: beforeSnap,
		NewValues: map[string]any{
			"name": hotel.Name, "city": hotel.City, "address": hotel.Address, "phone": hotel.Phone,
			"email": hotel.Email, "is_active": hotel.IsActive, "star_rating": hotel.StarRating,
			"check_in_time": hotel.CheckInTime, "check_out_time": hotel.CheckOutTime,
		},
	})
	if wantsJSON(r) {
		profile, _, _, _, err := services.From(r).Hotels.LoadHotelDetails(r, hotel, false, false)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{
			"hotel": hotel, "hotel_type_ids": profile.HotelTypeIDs, "traveller_type_ids": profile.TravellerTypeIDs,
			"amenity_ids": profile.AmenityIDs, "badge_ids": profile.BadgeIDs, "images": profile.Images, "nearby_places": profile.NearbyPlaces,
		})
	}
	inertia.Flash(r, "success", "Hotel profile saved.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func Destroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("hotel"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	hotel, err := services.From(r).Hotels.FindHotel(r, id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteHotel(hotel)); err != nil {
		return web.Fail(err)
	}
	deletedName, deletedID, city := hotel.Name, hotel.ID, hotel.City
	if err := services.From(r).Hotels.DeleteHotel(r, hotel); err != nil {
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelName: audit.StrPtr(deletedName), EntityType: "hotel", EntityID: audit.Int64Ptr(deletedID),
		Action: "hotel.deleted", Summary: "Deleted hotel \"" + deletedName + "\"",
		OldValues: map[string]any{"id": deletedID, "name": deletedName, "city": city},
	})
	if wantsJSON(r) {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Hotel deleted.")
	return web.Redirect("/hotels")
}

func wantsJSON(r *web.Request) bool { return r.WantsJSON() && r.Header.Get("X-Inertia") == "" }
