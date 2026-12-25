package services

import (
	"awesomeProject/internal/entities"
	"awesomeProject/internal/erro"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeSettlementStorage реализует только методы, нужные расчёту; вызов остальных — паника.
type fakeSettlementStorage struct {
	StorageReservation
	bookings map[int]entities.Booking
	saved    *entities.Settlement
}

func (f *fakeSettlementStorage) ReadBookingByReservationID(_ context.Context, id int) (*entities.Booking, error) {
	b, ok := f.bookings[id]
	if !ok {
		return nil, nil
	}
	return &b, nil
}

func (f *fakeSettlementStorage) SaveSettlement(_ context.Context, _ int, s entities.Settlement) error {
	f.saved = &s
	return nil
}

func stay(id int, room, checkIn, checkOut string) entities.Reservation {
	in, _ := time.Parse("2006-01-02 15:04", checkIn+" 14:00")
	out, _ := time.Parse("2006-01-02 15:04", checkOut+" 11:00")
	return entities.Reservation{Oid: id, RoomNumber: room, CheckIn: in, CheckOut: out}
}

func moveService() (*Service, *fakeSettlementStorage) {
	storage := &fakeSettlementStorage{bookings: map[int]entities.Booking{
		2005: {Reservation: stay(2005, "C505", "2026-12-25", "2026-12-27"), Settlement: &entities.Settlement{}},
	}}
	return &Service{storageReservation: storage}, storage
}

func assertValidation(t *testing.T, err error, contains string) {
	t.Helper()
	var e *erro.Err
	require.True(t, errors.As(err, &e), "ожидалась ошибка проверки, получено: %v", err)
	assert.Equal(t, erro.CodeValidation, e.Code)
	assert.Contains(t, e.Message(), contains)
}

func TestSaveSettlementMoveOnCheckOutDay(t *testing.T) {
	s, storage := moveService()
	from := 2005
	settlement := entities.Settlement{MovedFromID: &from, Commission: 6000, AgentName: " Ирина "}

	require.NoError(t, s.saveSettlement(context.Background(), stay(2006, "F108", "2026-12-27", "2027-01-16"), settlement))
	assert.Equal(t, "Ирина", storage.saved.AgentName)
	assert.Equal(t, 2005, *storage.saved.MovedFromID)

	err := s.saveSettlement(context.Background(), stay(2006, "F108", "2026-12-28", "2027-01-16"), settlement)
	assertValidation(t, err, "27.12.2026")
}

func TestSaveSettlementKeepsExistingMoveWhenDatesChange(t *testing.T) {
	s, storage := moveService()
	first := storage.bookings[2005]
	first.Settlement = &entities.Settlement{MovedTo: &entities.LinkedBooking{ID: 2006, RoomNumber: "F108"}}
	storage.bookings[2005] = first
	from := 2005

	err := s.saveSettlement(context.Background(), stay(2006, "F108", "2026-12-28", "2027-01-16"), entities.Settlement{MovedFromID: &from})
	assert.NoError(t, err)

	err = s.saveSettlement(context.Background(), stay(2007, "A206", "2026-12-27", "2027-01-16"), entities.Settlement{MovedFromID: &from})
	assertValidation(t, err, "F108")
}

func TestSaveSettlementRejectsBadInput(t *testing.T) {
	s, storage := moveService()
	booking := stay(2006, "F108", "2026-12-27", "2027-01-16")
	self, unknown := 2006, 99

	assertValidation(t, s.saveSettlement(context.Background(), booking, entities.Settlement{Commission: -1}), "отрицательной")
	assertValidation(t, s.saveSettlement(context.Background(), booking, entities.Settlement{MovedFromID: &self}), "неё же")
	assertValidation(t, s.saveSettlement(context.Background(), booking, entities.Settlement{MovedFromID: &unknown}), "не найдена")
	assert.Nil(t, storage.saved)

	// без переезда «платит при переезде» смысла не имеет
	require.NoError(t, s.saveSettlement(context.Background(), booking, entities.Settlement{PaysSeparately: true}))
	assert.False(t, storage.saved.PaysSeparately)
}
