import { useForm } from '@inertiajs/react';

import type { Hotel, HotelNearbyPlace, HotelSupplierDetail } from '../../types/models';
import type { AdminCurationData, HotelBuilderData } from './types';

interface HookProps {
    hotel: Hotel;
    hotelTypeIds: number[];
    travellerTypeIds: number[];
    amenityIds: number[];
    badgeIds: number[];
    nearbyPlaces: HotelNearbyPlace[];
    supplierDetail?: HotelSupplierDetail | null;
    isAdmin: boolean;
}

export function useHotelBuilderForms({
    hotel,
    hotelTypeIds,
    travellerTypeIds,
    amenityIds,
    badgeIds,
    nearbyPlaces,
    supplierDetail,
    isAdmin,
}: HookProps) {
    const hotelForm = useForm<HotelBuilderData>({
        name: hotel.name,
        star_rating: hotel.star_rating ? String(hotel.star_rating) : '',
        is_active: hotel.is_active,
        description: hotel.description ?? '',
        video_url: hotel.video_url ?? '',
        destination: hotel.destination ?? '',
        city: hotel.city,
        locality: hotel.locality ?? '',
        address: hotel.address,
        state: hotel.state ?? '',
        country: hotel.country,
        postal_code: hotel.postal_code ?? '',
        latitude: hotel.latitude ?? '',
        longitude: hotel.longitude ?? '',
        google_maps_url: hotel.google_maps_url ?? '',
        distance_airport: hotel.distance_airport ?? '',
        distance_city_center: hotel.distance_city_center ?? '',
        check_in_time: hotel.check_in_time ?? '',
        check_out_time: hotel.check_out_time ?? '',
        early_check_in_policy: hotel.early_check_in_policy ?? '',
        late_check_out_policy: hotel.late_check_out_policy ?? '',
        min_booking_days: String(hotel.min_booking_days || 1),
        booking_cutoff_days: String(hotel.booking_cutoff_days || 0),
        general_policies: hotel.general_policies ?? '',
        child_policy: hotel.child_policy ?? '',
        phone: hotel.phone ?? '',
        email: hotel.email ?? '',
        website: hotel.website ?? '',
        hotel_type_ids: hotelTypeIds,
        traveller_type_ids: travellerTypeIds,
        amenity_ids: amenityIds,
        nearby_places: nearbyPlaces.map((p) => ({ name: p.name, distance_text: p.distance_text })),
    });

    const adminForm = useForm<AdminCurationData>({
        is_featured: hotel.is_featured,
        badge_ids: badgeIds,
        supplier_name: supplierDetail?.supplier_name ?? '',
        supplier_contact: supplierDetail?.supplier_contact ?? '',
        supplier_email: supplierDetail?.supplier_email ?? '',
        emergency_contact: supplierDetail?.emergency_contact ?? '',
        contract_start_date: supplierDetail?.contract_start_date ?? '',
        contract_end_date: supplierDetail?.contract_end_date ?? '',
        internal_notes: supplierDetail?.internal_notes ?? '',
    });

    function save() {
        if (isAdmin) {
            adminForm.transform((d) => ({
                is_featured: d.is_featured,
                badge_ids: d.badge_ids,
                supplier_name: d.supplier_name || null,
                supplier_contact: d.supplier_contact || null,
                supplier_email: d.supplier_email || null,
                emergency_contact: d.emergency_contact || null,
                contract_start_date: d.contract_start_date || null,
                contract_end_date: d.contract_end_date || null,
                internal_notes: d.internal_notes || null,
            }));
            adminForm.patch(`/admin/hotels/${hotel.id}/curation`);
            return;
        }

        hotelForm.transform((d) => ({
            name: d.name,
            star_rating: d.star_rating ? Number(d.star_rating) : null,
            is_active: d.is_active,
            description: d.description || null,
            video_url: d.video_url || null,
            destination: d.destination || null,
            city: d.city,
            locality: d.locality || null,
            address: d.address,
            state: d.state || null,
            country: d.country,
            postal_code: d.postal_code || null,
            latitude: d.latitude || null,
            longitude: d.longitude || null,
            google_maps_url: d.google_maps_url || null,
            distance_airport: d.distance_airport || null,
            distance_city_center: d.distance_city_center || null,
            check_in_time: d.check_in_time || null,
            check_out_time: d.check_out_time || null,
            early_check_in_policy: d.early_check_in_policy || null,
            late_check_out_policy: d.late_check_out_policy || null,
            min_booking_days: Number(d.min_booking_days || 1),
            booking_cutoff_days: Number(d.booking_cutoff_days || 0),
            general_policies: d.general_policies || null,
            child_policy: d.child_policy || null,
            phone: d.phone || null,
            email: d.email || null,
            website: d.website || null,
            hotel_type_ids: d.hotel_type_ids,
            traveller_type_ids: d.traveller_type_ids,
            amenity_ids: d.amenity_ids,
            nearby_places: d.nearby_places,
        }));
        hotelForm.patch(`/hotels/${hotel.id}`);
    }

    function setHotelField<K extends keyof HotelBuilderData>(key: K, value: HotelBuilderData[K]) {
        hotelForm.setData((prev) => ({ ...prev, [key]: value }));
    }

    function setAdminField<K extends keyof AdminCurationData>(key: K, value: AdminCurationData[K]) {
        adminForm.setData((prev) => ({ ...prev, [key]: value }));
    }

    return { hotelForm, adminForm, setHotelField, setAdminField, save };
}
