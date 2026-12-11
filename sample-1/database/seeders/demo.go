package seeders

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

type demoHotelSpec struct {
	OwnerEmail     string
	Name           string
	Destination    string
	Locality       string
	Address        string
	City           string
	State          string
	Country        string
	StarRating     int
	IsFeatured     bool
	Description    string
	AirportDist    string
	CityDist       string
	Phone          string
	Email          string
	Website        string
	HotelTypes     []string
	TravellerTypes []string
	Amenities      []string
	Badges         []string
	Nearby         [][2]string
	SupplierName   string
	SupplierEmail  string
	Rooms          []demoRoomSpec
}

type demoRoomSpec struct {
	Name       string
	MaxAdults  int
	MaxKids    int
	TotalRooms int
	Allotment  int
	Price      string
	Currency   string
}

func seedDemoData(ctx context.Context) error {
	hotelierRoleID, err := db.SelectOne[int64](ctx, "SELECT id FROM roles WHERE name = ?", models.RoleHotelier)
	if err != nil {
		return fmt.Errorf("finding hotelier role: %w", err)
	}
	pwd, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	for _, h := range []struct{ Name, Email string }{
		{"Priya Sharma", "priya@grandhorizon.com"},
		{"Rohan Mehta", "rohan@alpinecrest.com"},
	} {
		if _, _, err := model.FirstOrCreate[models.User](
			ctx,
			db.Values{"email": h.Email},
			db.Values{"name": h.Name, "password": pwd, "role_id": &hotelierRoleID},
		); err != nil {
			return err
		}
	}

	for idx, sp := range demoSpecs() {
		// Seed the first 2 hotels with pre-purchased TripFactory allotment so the Agent Portal works immediately,
		// and leave the remaining 2 hotels unpurchased so Admin can buy allotment from them to publish live!
		if err := seedSingleHotel(ctx, sp, idx < 2); err != nil {
			return err
		}
	}

	return seedDemoAgentsAndBookings(ctx, pwd)
}

func seedDemoAgentsAndBookings(ctx context.Context, pwd string) error {
	agentRoleID, err := db.SelectOne[int64](ctx, "SELECT id FROM roles WHERE name = ?", models.RoleAgent)
	if err != nil {
		return fmt.Errorf("finding agent role: %w", err)
	}

	agents := []struct {
		Name, Email, Agency, Phone, City, Country string
	}{
		{"Skyline Travel Agent", "agent@example.com", "Skyline Holidays B2B", "+91 98111 22334", "New Delhi", "India"},
		{"Meera Kapoor", "meera@wanderlustb2b.com", "Wanderlust Corporate Travels", "+91 98204 55667", "Mumbai", "India"},
	}

	var primaryAgentID int64
	for idx, a := range agents {
		u, _, err := model.FirstOrCreate[models.User](
			ctx,
			db.Values{"email": a.Email},
			db.Values{"name": a.Name, "password": pwd, "role_id": &agentRoleID},
		)
		if err != nil {
			return fmt.Errorf("seeding agent %s: %w", a.Email, err)
		}
		if idx == 0 {
			primaryAgentID = u.ID
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO agent_profiles (user_id, agency_name, contact_phone, city, country, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (user_id) DO NOTHING
		`, u.ID, a.Agency, a.Phone, a.City, a.Country); err != nil {
			return fmt.Errorf("seeding agent profile %s: %w", a.Email, err)
		}
	}

	// Seed 2 sample confirmed bookings only when the bookings table is empty (keeps db:seed idempotent).
	existingBookings, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM bookings")
	if err != nil || existingBookings > 0 || primaryAgentID == 0 {
		return err
	}

	type roomRow struct {
		RoomTypeID int64  `db:"id"`
		HotelID    int64  `db:"hotel_id"`
		Currency   string `db:"currency"`
	}
	rooms, err := db.Select[roomRow](ctx, `
		SELECT rt.id, rt.hotel_id, rt.currency
		FROM room_types rt
		INNER JOIN hotels h ON h.id = rt.hotel_id
		WHERE h.is_active = true AND rt.is_active = true
		ORDER BY rt.id
		LIMIT 2
	`)
	if err != nil || len(rooms) == 0 {
		return err
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	sampleGuests := []struct {
		Ref, Name, Email, Phone, Note string
		StartOffset, Nights, Rooms    int
	}{
		{"TF-DEMO-1001", "Aarav Malhotra", "aarav.m@clientmail.com", "+91 98100 44112", "High floor room with sea/city view preferred.", 2, 2, 1},
		{"TF-DEMO-1002", "Neha Verma", "neha.verma@corp.in", "+91 98200 77889", "Early airport pickup requested via agent.", 4, 3, 2},
	}

	for i, rm := range rooms {
		if i >= len(sampleGuests) {
			break
		}
		g := sampleGuests[i]
		checkIn := today.AddDate(0, 0, g.StartOffset)
		checkOut := checkIn.AddDate(0, 0, g.Nights)

		type invRow struct {
			Date     time.Time `db:"date"`
			Price    string    `db:"price"`
			B2BPrice string    `db:"b2b_rate"`
		}
		nights, err := db.Select[invRow](ctx, `
			SELECT ri.date, ri.price::text AS price,
				COALESCE(ri.b2b_price, ROUND(ri.price * (1 + rt.b2b_markup_percent / 100.0), 2))::text AS b2b_rate
			FROM room_inventories ri
			INNER JOIN room_types rt ON rt.id = ri.room_type_id
			WHERE ri.room_type_id = ? AND ri.date >= ? AND ri.date < ?
				AND ri.is_closed = false AND (ri.platform_allotment - ri.booked_allotment) >= ?
			ORDER BY ri.date
		`, rm.RoomTypeID, checkIn, checkOut, g.Rooms)
		if err != nil || len(nights) != g.Nights {
			continue
		}

		bookingID, err := db.SelectOne[int64](ctx, `
			INSERT INTO bookings (
				booking_reference, agent_id, hotel_id, room_type_id,
				check_in, check_out, nights, rooms_count, guests_count,
				guest_name, guest_email, guest_phone, special_requests,
				currency, net_total, b2b_total, status, created_at, updated_at
			)
			SELECT
				?, ?, ?, ?,
				?, ?, ?, ?, ?,
				?, ?, ?, ?,
				?,
				SUM(ri.price * ?),
				SUM(COALESCE(ri.b2b_price, ROUND(ri.price * (1 + rt.b2b_markup_percent / 100.0), 2)) * ?),
				'confirmed', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
			FROM room_inventories ri
			INNER JOIN room_types rt ON rt.id = ri.room_type_id
			WHERE ri.room_type_id = ? AND ri.date >= ? AND ri.date < ?
			RETURNING id
		`,
			g.Ref, primaryAgentID, rm.HotelID, rm.RoomTypeID,
			checkIn, checkOut, g.Nights, g.Rooms, g.Rooms*2,
			g.Name, g.Email, g.Phone, g.Note,
			rm.Currency, g.Rooms, g.Rooms,
			rm.RoomTypeID, checkIn, checkOut,
		)
		if err != nil {
			return fmt.Errorf("seeding sample booking %s: %w", g.Ref, err)
		}

		for _, n := range nights {
			if _, err := db.Exec(ctx, `
				INSERT INTO booking_nights (booking_id, room_type_id, date, rooms_count, net_rate, b2b_rate, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			`, bookingID, rm.RoomTypeID, n.Date, g.Rooms, n.Price, n.B2BPrice); err != nil {
				return err
			}
			if _, err := db.Exec(ctx, `
				UPDATE room_inventories
				SET booked_allotment = booked_allotment + ?, updated_at = CURRENT_TIMESTAMP
				WHERE room_type_id = ? AND date = ?
			`, g.Rooms, rm.RoomTypeID, n.Date); err != nil {
				return err
			}
		}
	}

	return nil
}

func seedSingleHotel(ctx context.Context, sp demoHotelSpec, prePurchaseAllotment bool) error {
	ownerID, err := db.SelectOne[int64](ctx, "SELECT id FROM users WHERE email = ?", sp.OwnerEmail)
	if err != nil {
		return fmt.Errorf("finding owner %s: %w", sp.OwnerEmail, err)
	}

	hotel, _, err := model.FirstOrCreate[models.Hotel](
		ctx,
		db.Values{"hotelier_id": ownerID, "name": sp.Name},
		db.Values{
			"description":           sp.Description,
			"destination":           sp.Destination,
			"locality":              sp.Locality,
			"address":               sp.Address,
			"city":                  sp.City,
			"state":                 sp.State,
			"country":               sp.Country,
			"star_rating":           sp.StarRating,
			"is_featured":           sp.IsFeatured,
			"is_active":             true,
			"distance_airport":      sp.AirportDist,
			"distance_city_center":  sp.CityDist,
			"check_in_time":         "14:00",
			"check_out_time":        "11:00",
			"early_check_in_policy": "Subject to availability; half-day fee before 10:00",
			"late_check_out_policy": "Complimentary until 13:00; charges apply after",
			"min_booking_days":      1,
			"booking_cutoff_days":   0,
			"general_policies":      "Valid government photo ID required at check-in. Non-smoking rooms available on request.",
			"child_policy":          "Children under 6 stay complimentary with existing bedding.",
			"phone":                 sp.Phone,
			"email":                 sp.Email,
			"website":               sp.Website,
		},
	)
	if err != nil {
		return fmt.Errorf("seeding hotel %s: %w", sp.Name, err)
	}

	pivots := []struct {
		src, pivot, col string
		names           []string
	}{
		{"hotel_types", "hotel_hotel_types", "hotel_type_id", sp.HotelTypes},
		{"traveller_types", "hotel_traveller_types", "traveller_type_id", sp.TravellerTypes},
		{"amenities", "hotel_amenities", "amenity_id", sp.Amenities},
		{"badges", "hotel_badges", "badge_id", sp.Badges},
	}
	for _, p := range pivots {
		for _, n := range p.names {
			if _, err := db.Exec(ctx,
				fmt.Sprintf(`INSERT INTO %s (hotel_id, %s) SELECT ?, id FROM %s WHERE name = ? ON CONFLICT DO NOTHING`, p.pivot, p.col, p.src),
				hotel.ID, n,
			); err != nil {
				return err
			}
		}
	}

	if existing, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM hotel_nearby_places WHERE hotel_id = ?", hotel.ID); err == nil && existing == 0 {
		for idx, np := range sp.Nearby {
			if _, err := db.Exec(ctx,
				`INSERT INTO hotel_nearby_places (hotel_id, name, distance_text, sort_order, created_at, updated_at)
				 VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
				hotel.ID, np[0], np[1], idx+1,
			); err != nil {
				return err
			}
		}
	}

	if _, err := db.Exec(ctx,
		`INSERT INTO hotel_supplier_details (hotel_id, supplier_name, supplier_contact, supplier_email, emergency_contact, contract_start_date, contract_end_date, internal_notes, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, '2026-01-01', '2027-12-31', 'Preferred TripFactory B2B direct contracting partner.', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		 ON CONFLICT (hotel_id) DO NOTHING`,
		hotel.ID, sp.SupplierName, "+91 98200 11223", sp.SupplierEmail, "+91 98200 99887",
	); err != nil {
		return err
	}

	adminID, _ := db.SelectOne[int64](ctx, "SELECT id FROM users WHERE email = ?", "admin@example.com")
	today := time.Now().UTC().Truncate(24 * time.Hour)
	for rIdx, rm := range sp.Rooms {
		allotDefault := 0
		if prePurchaseAllotment {
			allotDefault = rm.Allotment
		}
		rt, _, err := model.FirstOrCreate[models.RoomType](
			ctx,
			db.Values{"hotel_id": hotel.ID, "name": rm.Name},
			db.Values{
				"description":                "Spacious B2B-ready category with modern furnishings and complimentary breakfast.",
				"max_occupancy":              rm.MaxAdults + rm.MaxKids,
				"total_rooms":                rm.TotalRooms,
				"base_price":                 rm.Price,
				"currency":                   rm.Currency,
				"default_platform_allotment": allotDefault,
				"is_active":                  true,
			},
		)
		if err != nil {
			return err
		}
		if !prePurchaseAllotment {
			continue
		}

		endDate := today.AddDate(0, 0, 20)
		poRef := fmt.Sprintf("PO-SEED-%d-%d", hotel.ID, rIdx+1)
		if adminID > 0 {
			_, _ = db.Exec(ctx, `
				INSERT INTO allotment_purchases (
					purchase_reference, purchased_by, hotel_id, room_type_id,
					start_date, end_date, rooms_per_night, net_rate, b2b_selling_price,
					total_net_cost, currency, status, notes, created_at, updated_at
				) VALUES (
					?, ?, ?, ?, ?, ?, ?, ?,
					ROUND(?::numeric * 1.10, 2),
					ROUND(?::numeric * ? * 21, 2),
					?, 'active', 'Initial TripFactory pre-purchased room block', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
				)
				ON CONFLICT (purchase_reference) DO NOTHING
			`, poRef, adminID, hotel.ID, rt.ID, today, endDate, rm.Allotment, rm.Price, rm.Price, rm.Price, rm.Allotment, rm.Currency)
		}

		for d := 0; d < 21; d++ {
			if _, err := db.Exec(ctx,
				`INSERT INTO room_inventories (room_type_id, date, available_rooms, platform_allotment, price, is_closed, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
				 ON CONFLICT (room_type_id, date) DO NOTHING`,
				rt.ID, today.AddDate(0, 0, d), rm.TotalRooms, rm.Allotment, rm.Price,
			); err != nil {
				return err
			}
		}
	}
	return nil
}
