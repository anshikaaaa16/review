package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/repositories"
	"app/services"
)

type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type fakeAgents struct{ profile *models.AgentProfile }

func (f fakeAgents) FindByUserID(context.Context, int64) (*models.AgentProfile, error) { return f.profile, nil }

type fakeSupply struct {
	hotel     *models.Hotel
	rt        *models.RoomType
	purchased bool
}

func (f fakeSupply) FindActiveHotel(context.Context, int64) (*models.Hotel, error)            { return f.hotel, nil }
func (f fakeSupply) FindActiveRoomType(context.Context, int64, int64) (*models.RoomType, error) { return f.rt, nil }
func (f fakeSupply) HasActiveAllotmentPurchase(context.Context, int64) (bool, error)          { return f.purchased, nil }

type fakeInv struct {
	rows        map[string]*models.RoomInventory
	incremented int
	decremented int
}

func (f *fakeInv) LockByRoomTypeAndDate(_ context.Context, _ int64, day date.Date) (*models.RoomInventory, error) {
	return f.rows[day.String()], nil
}
func (f *fakeInv) IncrementBooked(_ context.Context, _ int64, rooms int) error {
	f.incremented += rooms
	return nil
}
func (f *fakeInv) DecrementBooked(_ context.Context, _ int64, _ date.Date, rooms int) error {
	f.decremented += rooms
	return nil
}
func (f *fakeInv) UpsertPurchasedDay(context.Context, int64, date.Date, int, int, numeric.Decimal, numeric.Decimal) error {
	return nil
}
func (f *fakeInv) SetPlatformAllotment(context.Context, int64, int) error { return nil }

type fakeBookingRepo struct {
	created   *repositories.NewBookingRecord
	cancelled bool
	owned     *models.Booking
}

func (f *fakeBookingRepo) Create(_ context.Context, b repositories.NewBookingRecord, _ []repositories.NewBookingNightRecord) (int64, error) {
	f.created = &b
	return 77, nil
}
func (f *fakeBookingRepo) FindByIDForAgent(context.Context, int64, int64) (*models.Booking, error) { return f.owned, nil }
func (f *fakeBookingRepo) LockByID(context.Context, int64) (*models.Booking, error)                { return f.owned, nil }
func (f *fakeBookingRepo) FindNights(context.Context, int64) ([]models.BookingNight, error) {
	return []models.BookingNight{{RoomTypeID: 2, RoomsCount: 1}}, nil
}
func (f *fakeBookingRepo) MarkCancelled(context.Context, int64, *string) error {
	f.cancelled = true
	return nil
}
func (f *fakeBookingRepo) ListViewsForAgent(context.Context, int64) ([]repositories.AgentBookingView, error) {
	return nil, nil
}
func (f *fakeBookingRepo) FindViewForAgent(_ context.Context, _, id int64) (*repositories.AgentBookingView, error) {
	if f.created == nil {
		return &repositories.AgentBookingView{ID: id, Status: models.BookingStatusCancelled}, nil
	}
	return &repositories.AgentBookingView{ID: id, BookingReference: f.created.BookingReference, B2BTotal: f.created.B2BTotal, Status: f.created.Status}, nil
}

type fakeNotifier struct{ dispatchedID int64 }

func (f *fakeNotifier) DispatchViaPlatform(_ context.Context, id int64) error {
	f.dispatchedID = id
	return nil
}

func TestBookingServiceUnitWithMockRepositories(t *testing.T) {
	ctx := context.Background()
	stayDay := date.Of(time.Now().UTC().AddDate(0, 0, 5))
	nextDay := stayDay.AddDays(1)
	b2b := numeric.MustParse("6000.00")
	agentMarkup := numeric.MustParse("10.00")

	inv := &fakeInv{rows: map[string]*models.RoomInventory{
		stayDay.String(): {ID: 9, RoomTypeID: 2, Date: stayDay, PlatformAllotment: 5, BookedAllotment: 1, Price: numeric.MustParse("5000.00"), B2BPrice: &b2b},
	}}
	bRepo := &fakeBookingRepo{}
	notifier := &fakeNotifier{}
	svc := services.NewBookingService(
		fakeTx{}, bRepo, inv,
		fakeSupply{
			hotel:     &models.Hotel{ID: 1, Name: "Mock Resort", MinBookingDays: 1},
			rt:        &models.RoomType{ID: 2, HotelID: 1, MaxOccupancy: 2, Currency: "INR", B2BMarkupPercent: numeric.MustParse("10.00")},
			purchased: true,
		},
		fakeAgents{profile: &models.AgentProfile{UserID: 5, IsActive: true, MarkupOverridePercent: &agentMarkup}},
		services.NewPricingService(),
		notifier,
	)

	// 1. Valid booking: ₹6000 base B2B + 10% agent markup = ₹6600.00, increments allotment, dispatches confirmation
	view, err := svc.Create(ctx, services.CreateBookingInput{
		AgentID: 5, HotelID: 1, RoomTypeID: 2,
		CheckIn: stayDay.String(), CheckOut: nextDay.String(),
		RoomsCount: 1, GuestsCount: 2, GuestName: "Asha", GuestEmail: "asha@test.com", GuestPhone: "9999999999",
	})
	if err != nil {
		t.Fatalf("expected booking success, got %v", err)
	}
	if view.B2BTotal.String() != "6600.00" || inv.incremented != 1 || notifier.dispatchedID != 77 {
		t.Fatalf("unexpected result: total=%s inc=%d notif=%d", view.B2BTotal.String(), inv.incremented, notifier.dispatchedID)
	}

	// 2. Suspended agent blocked with ErrForbidden (zero DB required)
	svcSuspended := services.NewBookingService(
		fakeTx{}, bRepo, inv,
		fakeSupply{hotel: &models.Hotel{ID: 1}, rt: &models.RoomType{ID: 2}, purchased: true},
		fakeAgents{profile: &models.AgentProfile{UserID: 5, IsActive: false}},
		services.NewPricingService(), notifier,
	)
	_, err = svcSuspended.Create(ctx, services.CreateBookingInput{
		AgentID: 5, HotelID: 1, RoomTypeID: 2,
		CheckIn: stayDay.String(), CheckOut: nextDay.String(),
		RoomsCount: 1, GuestsCount: 2, GuestName: "Blocked", GuestEmail: "b@test.com", GuestPhone: "999",
	})
	if !errors.Is(err, services.ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}

	// 3. Cancellation releases allotment via mock repository
	bRepo.owned = &models.Booking{ID: 77, AgentID: 5, Status: models.BookingStatusConfirmed}
	if _, err := svc.CancelByAgent(ctx, 5, 77, nil); err != nil {
		t.Fatalf("cancel failed: %v", err)
	}
	if !bRepo.cancelled || inv.decremented != 1 {
		t.Fatalf("expected cancelled=true dec=1, got %v %d", bRepo.cancelled, inv.decremented)
	}
}
