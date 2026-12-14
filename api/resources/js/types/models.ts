export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    role_id: number | null;
    created_at: string;
    updated_at: string;
}

export interface Hotel {
    id: number;
    hotelier_id: number;
    name: string;
    star_rating: number | null;
    is_active: boolean;
    is_featured: boolean;
    description: string | null;
    featured_image_url: string | null;
    video_url: string | null;
    destination: string | null;
    city: string;
    locality: string | null;
    address: string;
    state: string | null;
    country: string;
    postal_code: string | null;
    latitude: string | null;
    longitude: string | null;
    google_maps_url: string | null;
    distance_airport: string | null;
    distance_city_center: string | null;
    check_in_time: string | null;
    check_out_time: string | null;
    early_check_in_policy: string | null;
    late_check_out_policy: string | null;
    min_booking_days: number;
    booking_cutoff_days: number;
    general_policies: string | null;
    child_policy: string | null;
    phone: string | null;
    email: string | null;
    website: string | null;
    created_at: string;
    updated_at: string;
}

export interface TaxonomyItem {
    id: number;
    name: string;
    slug: string;
    description: string | null;
    is_active: boolean;
    created_at: string;
    updated_at: string;
}

export interface MasterData {
    hotelTypes: TaxonomyItem[];
    travellerTypes: TaxonomyItem[];
    amenities: TaxonomyItem[];
    badges: TaxonomyItem[];
}

export interface HotelImage {
    id: number;
    hotel_id: number;
    image_url: string;
    sort_order: number;
}

export interface HotelNearbyPlace {
    id: number;
    hotel_id: number;
    name: string;
    distance_text: string;
    sort_order: number;
}

export interface HotelSupplierDetail {
    id: number;
    hotel_id: number;
    supplier_name: string | null;
    supplier_contact: string | null;
    supplier_email: string | null;
    emergency_contact: string | null;
    contract_start_date: string | null;
    contract_end_date: string | null;
    internal_notes: string | null;
}

export interface RoomType {
    id: number;
    hotel_id: number;
    name: string;
    description: string | null;
    max_occupancy: number;
    total_rooms: number;
    base_price: string;
    currency: string;
    default_platform_allotment: number;
    booking_mode: 'instant' | 'approval_required';
    is_active: boolean;
    created_at: string;
    updated_at: string;
}

export interface AuditLog {
    id: number;
    actor_id: number | null;
    actor_name: string;
    actor_email: string;
    actor_role: string;
    hotel_id: number | null;
    hotel_name: string | null;
    entity_type: string;
    entity_id: number | null;
    action: string;
    summary: string;
    old_values: string | null;
    new_values: string | null;
    created_at: string;
}

export interface RoleItem {
    id: number;
    name: string;
    description: string | null;
    is_superadmin?: boolean;
    portal_access?: string;
}

export interface PermissionItem {
    id: number;
    name: string;
    module: string;
    description: string | null;
}

export interface RoomInventory {
    id: number;
    room_type_id: number;
    date: string;
    available_rooms: number;
    platform_allotment: number;
    booked_allotment?: number;
    price: string;
    is_closed: boolean;
    created_at: string;
    updated_at: string;
}

export interface AuthState {
    user: User | null;
    role: string;
    permissions: string[];
}

export interface BrandConfig {
    brand_name: string;
    tagline: string;
    logo_url: string | null;
    primary_color: string;
    accent_color: string;
}

export interface SharedProps {
    name?: string;
    status?: string | null;
    branding?: BrandConfig;
    auth?: AuthState;
    [key: string]: unknown;
}
