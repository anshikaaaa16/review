package demo

func demoSpecs() []demoHotelSpec {
	return []demoHotelSpec{
		{
			OwnerEmail: "hotelier@example.com", Name: "Grand Horizon Beach Resort",
			Destination: "North Goa", Locality: "Calangute Beachfront", Address: "14 Sunset Promenade, Calangute",
			City: "Goa", State: "Goa", Country: "India", StarRating: 5, IsFeatured: true,
			Description: "Beachfront 5-star sanctuary with infinity pools, coastal dining, and spacious ocean-facing suites tailored for B2B leisure and MICE groups.",
			AirportDist: "38 km (50 mins)", CityDist: "12 km (20 mins)",
			Phone: "+91 832 227 9100", Email: "reservations@grandhorizon.example.com", Website: "https://grandhorizon.example.com",
			HotelTypes: []string{"Resort", "Luxury Villa"}, TravellerTypes: []string{"Family", "Couples", "Luxury"},
			Amenities:    []string{"Free Wi-Fi", "Swimming Pool", "Spa & Wellness", "Restaurant", "Airport Shuttle"},
			Badges:       []string{"Verified Partner", "Top Rated", "Luxury Collection"},
			Nearby:       [][2]string{{"Calangute Beach", "0.2 km"}, {"Fort Aguada", "6.5 km"}},
			SupplierName: "Horizon Hospitality Pvt Ltd", SupplierEmail: "contracts@grandhorizon.example.com",
			Rooms: []demoRoomSpec{
				{Name: "Ocean View Deluxe", MaxAdults: 2, MaxKids: 1, TotalRooms: 20, Allotment: 12, Price: "8500.00", Currency: "INR"},
				{Name: "Poolside Private Villa", MaxAdults: 4, MaxKids: 2, TotalRooms: 8, Allotment: 5, Price: "16500.00", Currency: "INR"},
			},
		},
		{
			OwnerEmail: "hotelier@example.com", Name: "Cityline Executive Suites",
			Destination: "Bengaluru Central", Locality: "Near MG Road", Address: "88 Residency Avenue, MG Road",
			City: "Bengaluru", State: "Karnataka", Country: "India", StarRating: 4, IsFeatured: false,
			Description: "Contemporary corporate hotel steps from MG Road metro with high-speed workspaces, boardrooms, and rooftop dining.",
			AirportDist: "34 km (45 mins)", CityDist: "1.5 km (5 mins)",
			Phone: "+91 80 4112 7700", Email: "desk@citylinesuites.example.com", Website: "https://citylinesuites.example.com",
			HotelTypes: []string{"Business Hotel", "City Hotel"}, TravellerTypes: []string{"Business", "Solo"},
			Amenities:    []string{"Free Wi-Fi", "Fitness Center", "Conference Hall", "24/7 Room Service", "Free Parking"},
			Badges:       []string{"Verified Partner", "Instant Confirmation"},
			Nearby:       [][2]string{{"MG Road Metro", "0.4 km"}, {"Cubbon Park", "1.8 km"}},
			SupplierName: "Cityline Urban Stays LLP", SupplierEmail: "b2b@citylinesuites.example.com",
			Rooms: []demoRoomSpec{
				{Name: "Executive King", MaxAdults: 2, MaxKids: 1, TotalRooms: 30, Allotment: 18, Price: "5400.00", Currency: "INR"},
				{Name: "Club Corner Suite", MaxAdults: 3, MaxKids: 1, TotalRooms: 10, Allotment: 6, Price: "9200.00", Currency: "INR"},
			},
		},
		{
			OwnerEmail: "priya@grandhorizon.com", Name: "Royal Haveli Heritage Palace",
			Destination: "Jaipur Heritage", Locality: "Bani Park", Address: "7 Sawai Courtyard, Bani Park",
			City: "Jaipur", State: "Rajasthan", Country: "India", StarRating: 5, IsFeatured: true,
			Description: "Restored sandstone haveli featuring frescoed courtyards, traditional royal hospitality, and curated cultural evenings.",
			AirportDist: "14 km (25 mins)", CityDist: "3 km (10 mins)",
			Phone: "+91 141 220 4400", Email: "stay@royalhaveli.example.com", Website: "https://royalhaveli.example.com",
			HotelTypes: []string{"Heritage Property", "Boutique Hotel"}, TravellerTypes: []string{"Couples", "Luxury", "Groups"},
			Amenities:    []string{"Free Wi-Fi", "Swimming Pool", "Spa & Wellness", "Restaurant", "Free Parking"},
			Badges:       []string{"Verified Partner", "Luxury Collection"},
			Nearby:       [][2]string{{"Hawa Mahal", "3.4 km"}, {"Amber Fort", "11 km"}},
			SupplierName: "Rajputana Heritage Estates", SupplierEmail: "sales@royalhaveli.example.com",
			Rooms: []demoRoomSpec{
				{Name: "Courtyard Heritage Room", MaxAdults: 2, MaxKids: 1, TotalRooms: 16, Allotment: 10, Price: "11200.00", Currency: "INR"},
				{Name: "Maharaja Grand Suite", MaxAdults: 3, MaxKids: 2, TotalRooms: 4, Allotment: 3, Price: "22000.00", Currency: "INR"},
			},
		},
		{
			OwnerEmail: "rohan@alpinecrest.com", Name: "Alpine Crest Mountain Lodge",
			Destination: "Shimla Hills", Locality: "Near Mall Road", Address: "22 Cedar Ridge, Shimla",
			City: "Shimla", State: "Himachal Pradesh", Country: "India", StarRating: 4, IsFeatured: false,
			Description: "Warm timber-and-stone hill retreat overlooking snow-dusted cedar valleys with panoramic terraces and fireside lounges.",
			AirportDist: "21 km (40 mins)", CityDist: "2 km (8 mins)",
			Phone: "+91 177 280 3300", Email: "hello@alpinecrest.example.com", Website: "https://alpinecrest.example.com",
			HotelTypes: []string{"Boutique Hotel", "Resort"}, TravellerTypes: []string{"Family", "Couples", "Groups"},
			Amenities:    []string{"Free Wi-Fi", "Restaurant", "Free Parking", "Pet Friendly"},
			Badges:       []string{"Eco Certified", "Top Rated"},
			Nearby:       [][2]string{{"The Ridge", "1.9 km"}, {"Jakhu Temple", "3.2 km"}},
			SupplierName: "Himalayan Crest Retreats", SupplierEmail: "partner@alpinecrest.example.com",
			Rooms: []demoRoomSpec{
				{Name: "Valley View Studio", MaxAdults: 2, MaxKids: 1, TotalRooms: 18, Allotment: 10, Price: "6200.00", Currency: "INR"},
				{Name: "Cedar Family Chalet", MaxAdults: 4, MaxKids: 2, TotalRooms: 6, Allotment: 4, Price: "11500.00", Currency: "INR"},
			},
		},
	}
}
