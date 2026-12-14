package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/confirmations"
	"app/repositories"
)

type platformConfirmationAdapter struct{}

func (platformConfirmationAdapter) DispatchViaPlatform(ctx context.Context, bookingID int64) error {
	return confirmations.DispatchViaPlatform(ctx, bookingID)
}

// Services is the central dependency injection container wired into Laravel for Go.
// Controllers access business services via services.From(r) without coupling to SQL/DB details.
// Services is the central 1:1 resource dependency injection container wired into Laravel for Go.
// Controllers resolve focused domain services via services.From(r) without touching SQL or models.
type Services struct {
	Pricing         *PricingService
	Bookings        *BookingService
	Allotments      *AllotmentService
	Branding        *BrandingService
	Catalog         *CatalogService
	Auth            *AuthService
	Dashboards      *DashboardService
	Ops             *OpsService
	Users           *UserService
	Roles           *RoleService
	Taxonomies      *TaxonomyService
	Agents          *AgentService
	HotelCuration   *HotelCurationService
	Hoteliers       *HotelierService
	Account         *AccountService
	Hotels          *HotelService
	RoomTypes       *RoomTypeService
	RoomInventories *RoomInventoryService
}

func New(env *config.Env, app *laravel.App) Services {
	tx := repositories.PostgresTxRunner{}
	bookingRepo := repositories.PostgresBookingRepo{}
	inventoryRepo := repositories.PostgresInventoryRepo{}
	supplyRepo := repositories.PostgresHotelSupplyRepo{}
	agentProfileRepo := repositories.PostgresAgentProfileRepo{}
	allotmentRepo := repositories.PostgresAllotmentPurchaseRepo{}
	brandingRepo := repositories.PostgresBrandingRepo{}
	catalogRepo := repositories.PostgresCatalogRepo{}
	authRepo := repositories.PostgresAuthRepo{}
	dashboardRepo := repositories.PostgresDashboardRepo{}
	opsBookingRepo := repositories.PostgresOpsBookingRepo{}
	opsPurchaseRepo := repositories.PostgresOpsPurchaseRepo{}
	adminAgentRepo := repositories.PostgresAdminAgentRepo{}
	curationRepo := repositories.PostgresHotelCurationRepo{}
	userRepo := repositories.PostgresUserRepo{}
	roleRepo := repositories.PostgresRoleRepo{}
	taxonomyRepo := repositories.PostgresMasterDataRepo{}
	hotelRepo := repositories.PostgresHotelRepo{}
	roomRepo := repositories.PostgresRoomRepo{}

	pricing := NewPricingService()

	return Services{
		Pricing: pricing,
		Bookings: NewBookingService(
			tx, bookingRepo, inventoryRepo, supplyRepo, agentProfileRepo, pricing, platformConfirmationAdapter{},
		),
		Allotments:      NewAllotmentService(tx, allotmentRepo, inventoryRepo, supplyRepo),
		Branding:        NewBrandingService(brandingRepo),
		Catalog:         NewCatalogService(catalogRepo, agentProfileRepo, pricing),
		Auth:            NewAuthService(authRepo, agentProfileRepo),
		Dashboards:      NewDashboardService(dashboardRepo),
		Ops:             NewOpsService(tx, opsBookingRepo, opsPurchaseRepo, bookingRepo, allotmentRepo, inventoryRepo),
		Users:           NewUserService(tx, userRepo, roleRepo),
		Roles:           NewRoleService(tx, roleRepo),
		Taxonomies:      NewTaxonomyService(taxonomyRepo),
		Agents:          NewAgentService(tx, adminAgentRepo),
		HotelCuration:   NewHotelCurationService(tx, curationRepo),
		Hoteliers:       NewHotelierService(userRepo),
		Account:         NewAccountService(userRepo),
		Hotels:          NewHotelService(tx, hotelRepo, userRepo),
		RoomTypes:       NewRoomTypeService(roomRepo),
		RoomInventories: NewRoomInventoryService(tx, roomRepo),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
