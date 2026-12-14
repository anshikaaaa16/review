package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_09_065535_create_roles_table", Run: createRolesTable},
	{Name: "2026_12_09_070933_create_permissions_table", Run: createPermissionsTable},
	{Name: "2026_12_09_071214_create_role_permissions_table", Run: createRolePermissionsTable},
	{Name: "2026_12_09_081254_add_role_id_to_users_table", Run: addRoleIdToUsersTable},
	{Name: "2026_12_09_100000_create_hotels_table", Run: createHotelsTable},
	{Name: "2026_12_09_100100_create_room_types_table", Run: createRoomTypesTable},
	{Name: "2026_12_09_100200_create_room_inventories_table", Run: createRoomInventoriesTable},
	{Name: "2026_12_09_110000_extend_hotels_table", Run: extendHotelsTable},
	{Name: "2026_12_09_110100_create_hotel_taxonomies_tables", Run: createHotelTaxonomiesTables},
	{Name: "2026_12_09_110200_create_hotel_profile_child_tables", Run: createHotelProfileChildTables},
	{Name: "2026_12_10_100000_create_api_tokens_and_b2b_pricing", Run: createAPITokensAndB2BPricing},
	{Name: "2026_12_10_100100_create_bookings_tables", Run: createBookingsTables},
	{Name: "2026_12_10_120000_create_superadmin_permissions_audit_and_booking_mode", Run: createSuperadminPermissionsAuditAndBookingMode},
	{Name: "2026_12_10_140000_create_allotment_purchases_table", Run: createAllotmentPurchasesTable},
	{Name: "2026_12_10_150000_add_review_fields_to_allotment_purchases", Run: addReviewFieldsToAllotmentPurchases},
	{Name: "2026_12_10_160000_add_confirmation_tracking_to_bookings", Run: addConfirmationTrackingToBookings},
	{Name: "2026_12_10_170000_create_brand_settings_table", Run: createBrandSettingsTable},
	{Name: "2026_12_10_180000_create_admin_hotels_scope", Run: createAdminHotelsScope},
	{Name: "2026_12_10_190000_add_created_by_to_users", Run: addCreatedByToUsers},
	{Name: "2026_12_10_200000_add_rbac_flags_to_roles", Run: addRBACFlagsToRoles},
}
