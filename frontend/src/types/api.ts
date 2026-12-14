export interface User {
    id: number;
    name: string;
    email: string;
}

export interface AgentProfile {
    id: number;
    user_id: number;
    agency_name: string;
    contact_phone: string | null;
    city: string | null;
    country: string | null;
    markup_override_percent: string | null;
    is_active: boolean;
}

export interface AgentBookingStats {
    total_bookings: number;
    confirmed_bookings: number;
    cancelled_bookings: number;
    total_rooms_booked: number;
    confirmed_spend: string;
}

export interface TaxonomyItem {
    id: number;
    name: string;
    slug: string;
    description: string | null;
}

export interface TaxonomiesResponse {
    cities: string[];
    hotel_types: TaxonomyItem[];
    amenities: TaxonomyItem[];
    badges: TaxonomyItem[];
    traveller_types: TaxonomyItem[];
}

export interface SearchMeta {
    check_in: string;
    check_out: string;
    nights: number;
    rooms: number;
    guests: number;
}

export interface HotelSearchItem {
    id: number;
    name: string;
    star_rating: number | null;
    is_featured: boolean;
    description: string | null;
    featured_image_url: string | null;
    destination: string | null;
    city: string;
    locality: string | null;
    address: string;
    country: string;
    distance_airport: string | null;
    distance_city_center: string | null;
    check_in_time: string | null;
    check_out_time: string | null;
    general_policies: string | null;
    child_policy: string | null;
    phone: string | null;
    email: string | null;
    badges: TaxonomyItem[];
    hotel_types: TaxonomyItem[];
    amenities: TaxonomyItem[];
    available_room_types: number;
    total_remaining_allotment: number;
    lowest_nightly_b2b_rate: string | null;
    lowest_total_b2b_price: string | null;
    currency: string;
    has_availability: boolean;
}

export interface NightQuote {
    date: string;
    b2b_rate: string;
    platform_allotment: number;
    booked_allotment: number;
    remaining_allotment: number;
    is_closed: boolean;
}

export interface RoomStayQuote {
    room_type_id: number;
    name: string;
    description: string | null;
    max_occupancy: number;
    currency: string;
    booking_mode: 'instant' | 'approval_required';
    remaining_allotment: number;
    is_available: boolean;
    unavailable_reason?: string;
    avg_nightly_b2b_rate: string;
    total_b2b_price: string;
    nights: NightQuote[];
}

export interface HotelImage {
    id: number;
    image_url: string;
    sort_order: number;
}

export interface HotelNearbyPlace {
    id: number;
    name: string;
    distance_text: string;
}

export interface HotelDetailResponse {
    search: SearchMeta;
    hotel: HotelSearchItem;
    gallery: HotelImage[];
    nearby_places: HotelNearbyPlace[];
    badges: TaxonomyItem[];
    hotel_types: TaxonomyItem[];
    amenities: TaxonomyItem[];
    traveller_types: TaxonomyItem[];
    room_quotes: RoomStayQuote[];
}

export interface BookingNight {
    date: string;
    rooms_count: number;
    b2b_rate: string;
    line_total: string;
}

export interface AgentBooking {
    id: number;
    booking_reference: string;
    hotel_id: number;
    hotel_name: string;
    hotel_city: string;
    hotel_country: string;
    hotel_address: string;
    hotel_phone: string | null;
    hotel_image_url: string | null;
    room_type_id: number;
    room_type_name: string;
    check_in: string;
    check_out: string;
    nights: number;
    rooms_count: number;
    guests_count: number;
    guest_name: string;
    guest_email: string;
    guest_phone: string;
    special_requests: string | null;
    currency: string;
    b2b_total: string;
    status: 'pending_approval' | 'confirmed' | 'rejected' | 'cancelled';
    hotel_confirmation_number?: string | null;
    hotel_confirmed_at?: string | null;
    confirmation_sent_at?: string | null;
    booking_mode?: 'instant' | 'approval_required';
    rejection_reason?: string | null;
    cancelled_at: string | null;
    cancellation_reason: string | null;
    created_at: string;
    nightly_breakdown?: BookingNight[];
}

export interface AvailabilityCalendarDay {
    date: string;
    day: number;
    weekday: number;
    is_past: boolean;
    status: 'available' | 'low' | 'sold_out' | 'closed';
    platform_allotment: number;
    booked_allotment: number;
    remaining_allotment: number;
    is_closed: boolean;
    b2b_rate: string;
}

export interface AvailabilityCalendarResponse {
    hotel_id: number;
    month: string;
    month_label: string;
    room_type: {
        id: number;
        name: string;
        currency: string;
        booking_mode: 'instant' | 'approval_required';
    };
    days: AvailabilityCalendarDay[];
}
