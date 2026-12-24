package services

import (
	"awesomeProject/internal/entities"
	"awesomeProject/internal/erro"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const checkedInTypeID = 2

type fakeCheckInStorage struct {
	booking  *entities.Booking
	owners   []entities.ApartmentOwner
	statuses []entities.ReservationStatus
	created  int
}

func (f *fakeCheckInStorage) ReadBookingByReservationID(_ context.Context, id int) (*entities.Booking, error) {
	if f.booking == nil || f.booking.Reservation.Oid != id {
		return nil, nil
	}
	b := *f.booking
	b.Statuses = append([]entities.ReservationStatus(nil), f.statuses...)
	return &b, nil
}
func (f *fakeCheckInStorage) ReadApartmentOwners(context.Context, string) ([]entities.ApartmentOwner, error) {
	return f.owners, nil
}
func (f *fakeCheckInStorage) ReadStatusTypeIDByCode(_ context.Context, code string) (int, bool, error) {
	if code == entities.StatusCodeGuestCheckedIn {
		return checkedInTypeID, true, nil
	}
	return 0, false, nil
}
func (f *fakeCheckInStorage) GetActiveReservationStatusByType(_ context.Context, _, typeID int) (*entities.ReservationStatus, error) {
	for _, s := range f.statuses {
		if s.StatusTypeID == typeID {
			return &s, nil
		}
	}
	return nil, nil
}
func (f *fakeCheckInStorage) CreateReservationStatus(_ context.Context, rs entities.ReservationStatus) (*entities.ReservationStatus, error) {
	f.created++
	rs.StatusCode = entities.StatusCodeGuestCheckedIn
	f.statuses = append(f.statuses, rs)
	return &rs, nil
}

type noTx struct{}

func (noTx) WithTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func testBooking() *entities.Booking {
	return &entities.Booking{
		Guest: entities.Guest{Name: "Иван Петров", Phone: "+7 900 123-45-67"},
		Reservation: entities.Reservation{
			Oid: 7, RoomNumber: "Serenity 101", Adult: 2, Children: 1, Days: 5,
			CheckIn:  time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC),
			CheckOut: time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC),
		},
		ReservationInfo: entities.ReservationInfo{
			ActualCheckIn:  time.Date(2026, 12, 14, 14, 0, 0, 0, time.UTC),
			ActualCheckOut: time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC),
		},
	}
}

// newCheckInService — «сейчас» задаётся в часовом поясе Бангкока.
func newCheckInService(t *testing.T, storage *fakeCheckInStorage, now string) *ServiceCheckIn {
	loc, err := time.LoadLocation("Asia/Bangkok")
	require.NoError(t, err)
	s := NewServiceCheckIn(storage, noTx{}, loc)
	at, err := time.ParseInLocation("2006-01-02 15:04", now, loc)
	require.NoError(t, err)
	s.now = func() time.Time { return at.UTC() }
	return s
}

func TestMarkCheckedInNotBeforeCheckInDay(t *testing.T) {
	storage := &fakeCheckInStorage{booking: testBooking()}

	// 13 декабря, 23:30 по Бангкоку (16:30 UTC) — ещё день до заезда
	_, err := newCheckInService(t, storage, "2026-12-13 23:30").MarkCheckedIn(context.Background(), 7, uuid.New())
	var e *erro.Err
	require.True(t, errors.As(err, &e))
	assert.Equal(t, erro.CodeValidation, e.Code)
	assert.Contains(t, e.Message(), "14.12.2026")
	assert.Zero(t, storage.created)

	// 14 декабря, 06:30 по Бангкоку (13 декабря 23:30 UTC) — уже день заезда
	booking, err := newCheckInService(t, storage, "2026-12-14 06:30").MarkCheckedIn(context.Background(), 7, uuid.New())
	require.NoError(t, err)
	assert.Equal(t, 1, storage.created)
	require.Len(t, booking.Statuses, 1)
	assert.Equal(t, checkedInTypeID, booking.Statuses[0].StatusTypeID)
}

func TestMarkCheckedInIsIdempotent(t *testing.T) {
	storage := &fakeCheckInStorage{booking: testBooking()}
	s := newCheckInService(t, storage, "2026-12-15 10:00")

	_, err := s.MarkCheckedIn(context.Background(), 7, uuid.New())
	require.NoError(t, err)
	_, err = s.MarkCheckedIn(context.Background(), 7, uuid.New())
	require.NoError(t, err)
	assert.Equal(t, 1, storage.created, "повторное нажатие не создаёт второй статус")
}

func TestMarkCheckedInUsesPlannedDateWithoutActual(t *testing.T) {
	b := testBooking()
	b.ReservationInfo = entities.ReservationInfo{}
	b.Reservation.CheckIn = time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	storage := &fakeCheckInStorage{booking: b}

	_, err := newCheckInService(t, storage, "2026-12-15 12:00").MarkCheckedIn(context.Background(), 7, uuid.New())
	assert.Error(t, err)
}

func TestMarkCheckedInUnknownReservation(t *testing.T) {
	storage := &fakeCheckInStorage{booking: testBooking()}
	_, err := newCheckInService(t, storage, "2026-12-15 12:00").MarkCheckedIn(context.Background(), 99, uuid.New())
	assert.ErrorIs(t, err, erro.ErrNotFound)
}

func TestCheckStatusAllowedOnlyGuardsCheckedIn(t *testing.T) {
	storage := &fakeCheckInStorage{booking: testBooking()}
	s := newCheckInService(t, storage, "2026-12-10 12:00")

	assert.Error(t, s.CheckStatusAllowed(context.Background(), 7, checkedInTypeID))
	assert.NoError(t, s.CheckStatusAllowed(context.Background(), 7, 1), "другие статусы до заезда ставить можно")
}

func TestOwnerMessagesRespectOwnerPermissions(t *testing.T) {
	full := entities.NewPermissions(entities.PermBookingFieldAll)
	limited := entities.NewPermissions(
		entities.PermBookingFieldPrefix+entities.BookingFieldRoomNumber,
		entities.PermBookingFieldPrefix+entities.BookingFieldCheckIn,
		entities.PermBookingFieldPrefix+entities.BookingFieldCheckOut,
	)
	booking := testBooking()
	booking.Reservation.Price = 73000
	booking.Reservation.Children = 0
	storage := &fakeCheckInStorage{
		booking: booking,
		owners: []entities.ApartmentOwner{
			{UserID: uuid.New(), Name: "Анна", Phone: "+66 81 234 5678", Permissions: full},
			{UserID: uuid.New(), Name: "Борис", Phone: "", Permissions: limited},
		},
	}

	messages, err := newCheckInService(t, storage, "2026-12-14 15:00").OwnerMessages(context.Background(), 7)
	require.NoError(t, err)
	require.Len(t, messages, 2)

	assert.Equal(t, "Здравствуйте\n"+
		"\n"+
		"Гость заехал\n"+
		"\n"+
		"name : Иван Петров\n"+
		"phone : +7 900 123-45-67\n"+
		"roomNumber : Serenity 101\n"+
		"check_in : 2026-12-14\n"+
		"check_out : 2026-12-19\n"+
		"price : 73000\n"+
		"adult : 2\n"+
		"children : 0\n"+
		"\n"+
		"70% 51100 бат ваш доход", messages[0].Text)
	assert.Contains(t, messages[0].URL, "https://wa.me/66812345678?text=")
	assert.NotContains(t, messages[0].URL, "+", "пробелы кодируются как %20")

	// роль без имени, телефона и цены: этих строк и дохода нет
	assert.Equal(t, "Здравствуйте\n\nГость заехал\n\n"+
		"roomNumber : Serenity 101\ncheck_in : 2026-12-14\ncheck_out : 2026-12-19", messages[1].Text)
	assert.Empty(t, messages[1].URL, "без телефона ссылки нет")
}

func TestOwnerIncomeIsRoundedDown(t *testing.T) {
	b := testBooking()
	b.Reservation.Price = 12347 // 70% = 8642.9
	text := checkInMessageText(entities.ApartmentOwner{Permissions: entities.NewPermissions(entities.PermBookingFieldAll)}, *b)
	assert.True(t, strings.HasSuffix(text, "\n70% 8642 бат ваш доход"), text)
}

func TestWhatsAppURLNormalizesPhone(t *testing.T) {
	assert.Equal(t, "https://wa.me/79001234567?text=a%20b", whatsAppURL("+7 (900) 123-45-67", "a b"))
	assert.Equal(t, "https://wa.me/66812345678?text=x", whatsAppURL("0066812345678", "x"))
	assert.Empty(t, whatsAppURL("12345", "x"))
	assert.Empty(t, whatsAppURL("", "x"))
}
