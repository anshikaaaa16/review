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
type Services struct {
	Pricing     *PricingService
	Bookings    *BookingService
	Allotments  *AllotmentService
	Branding    *BrandingService
	Catalog     *CatalogService
	Auth        *AuthService
	Dashboards  *DashboardService
	Ops         *OpsService
	AdminAgents *AdminAgentService
	Hoteliers   *HotelierAdminService
	AdminCore   *AdminCoreService
	Hotels      *HotelService
	Rooms       *RoomService
}

func New(env *config.Env, app *laravel.App) Services {
	tx := repositories.PostgresTxRunner{}
	bookingRepo := repositories.PostgresBookingRepo{}
	inventoryRepo := repositories.PostgresInventoryRepo{}
	supplyRepo := repositories.PostgresHotelSupplyRepo{}
	agentRepo := repositories.PostgresAgentProfileRepo{}
	allotmentRepo := repositories.PostgresAllotmentPurchaseRepo{}
	brandingRepo := repositories.PostgresBrandingRepo{}
	catalogRepo := repositories.PostgresCatalogRepo{}
	authRepo := repositories.PostgresAuthRepo{}
	dashboardRepo := repositories.PostgresDashboardRepo{}
	opsBookingRepo := repositories.PostgresOpsBookingRepo{}
	opsPurchaseRepo := repositories.PostgresOpsPurchaseRepo{}
	adminAgentRepo := repositories.PostgresAdminAgentRepo{}
	curationRepo := repositories.PostgresHotelCurationRepo{}
	usersAdminRepo := repositories.PostgresUsersAdminRepo{}
	masterDataRepo := repositories.PostgresMasterDataRepo{}
	hotelRepo := repositories.PostgresHotelRepo{}
	roomRepo := repositories.PostgresRoomRepo{}

	pricing := NewPricingService()

	return Services{
		Pricing: pricing,
		Bookings: NewBookingService(
			tx, bookingRepo, inventoryRepo, supplyRepo, agentRepo, pricing, platformConfirmationAdapter{},
		),
		Allotments:  NewAllotmentService(tx, allotmentRepo, inventoryRepo, supplyRepo),
		Branding:    NewBrandingService(brandingRepo),
		Catalog:     NewCatalogService(catalogRepo, agentRepo, pricing),
		Auth:        NewAuthService(authRepo, agentRepo),
		Dashboards:  NewDashboardService(dashboardRepo),
		Ops:         NewOpsService(tx, opsBookingRepo, opsPurchaseRepo, bookingRepo, allotmentRepo, inventoryRepo),
		AdminAgents: NewAdminAgentService(tx, adminAgentRepo, curationRepo),
		Hoteliers:   NewHotelierAdminService(usersAdminRepo),
		AdminCore:   NewAdminCoreService(tx, usersAdminRepo, masterDataRepo),
		Hotels:      NewHotelService(tx, hotelRepo, usersAdminRepo),
		Rooms:       NewRoomService(tx, roomRepo),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

