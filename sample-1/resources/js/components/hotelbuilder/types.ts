export interface NearbyDraft {
    name: string;
    distance_text: string;
}

export interface HotelBuilderData {
    name: string;
    star_rating: string;
    is_active: boolean;
    description: string;
    video_url: string;
    destination: string;
    city: string;
    locality: string;
    address: string;
    state: string;
    country: string;
    postal_code: string;
    latitude: string;
    longitude: string;
    google_maps_url: string;
    distance_airport: string;
    distance_city_center: string;
    check_in_time: string;
    check_out_time: string;
    early_check_in_policy: string;
    late_check_out_policy: string;
    min_booking_days: string;
    booking_cutoff_days: string;
    general_policies: string;
    child_policy: string;
    phone: string;
    email: string;
    website: string;
    hotel_type_ids: number[];
    traveller_type_ids: number[];
    amenity_ids: number[];
    nearby_places: NearbyDraft[];
}

export interface AdminCurationData {
    is_featured: boolean;
    badge_ids: number[];
    supplier_name: string;
    supplier_contact: string;
    supplier_email: string;
    emergency_contact: string;
    contract_start_date: string;
    contract_end_date: string;
    internal_notes: string;
}
