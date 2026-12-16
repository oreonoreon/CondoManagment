package services

import (
	"awesomeProject/internal/entities"
	"awesomeProject/internal/erro"
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ServiceCheckIn — отметка «Гость заехал» и сообщения собственникам в WhatsApp.
type ServiceCheckIn struct {
	storage StorageCheckIn
	tx      TransactionManager
	loc     *time.Location   // часовой пояс объектов: по нему считается «сегодня»
	now     func() time.Time // подменяется в тестах
}

type StorageCheckIn interface {
	ReadBookingByReservationID(ctx context.Context, reservationID int) (*entities.Booking, error)
	ReadApartmentOwners(ctx context.Context, roomNumber string) ([]entities.ApartmentOwner, error)
	ReadStatusTypeIDByCode(ctx context.Context, code string) (int, bool, error)
	GetActiveReservationStatusByType(ctx context.Context, reservationID, statusTypeID int) (*entities.ReservationStatus, error)
	CreateReservationStatus(ctx context.Context, rs entities.ReservationStatus) (*entities.ReservationStatus, error)
}

var errCheckInStatusMissing = errors.New("status type " + entities.StatusCodeGuestCheckedIn + " not found in status_types")

func NewServiceCheckIn(storage StorageCheckIn, tx TransactionManager, loc *time.Location) *ServiceCheckIn {
	if loc == nil {
		loc = time.UTC
	}
	return &ServiceCheckIn{storage: storage, tx: tx, loc: loc, now: time.Now}
}

// MarkCheckedIn ставит брони статус «Гость заехал» (если он ещё не стоит) и возвращает бронь
// с актуальными статусами. До дня заезда отметить нельзя.
func (s *ServiceCheckIn) MarkCheckedIn(ctx context.Context, reservationID int, setBy uuid.UUID) (*entities.Booking, error) {
	var result *entities.Booking
	err := s.tx.WithTransaction(ctx, func(ctx context.Context) error {
		booking, err := s.readBooking(ctx, reservationID)
		if err != nil {
			return err
		}
		if err := s.checkDay(*booking); err != nil {
			return err
		}

		statusTypeID, err := s.checkedInStatusTypeID(ctx)
		if err != nil {
			return err
		}
		existing, err := s.storage.GetActiveReservationStatusByType(ctx, reservationID, statusTypeID)
		if err != nil {
			return err
		}
		if existing == nil {
			_, err = s.storage.CreateReservationStatus(ctx, entities.ReservationStatus{
				ReservationID: reservationID,
				StatusTypeID:  statusTypeID,
				IsActive:      true,
				SetBy:         &setBy,
			})
			if err != nil {
				return err
			}
		}

		result, err = s.readBooking(ctx, reservationID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CheckStatusAllowed не даёт включить статус «Гость заехал» до дня заезда
// (используется и при переключении статусов из календаря).
func (s *ServiceCheckIn) CheckStatusAllowed(ctx context.Context, reservationID, statusTypeID int) error {
	checkedInID, err := s.checkedInStatusTypeID(ctx)
	if errors.Is(err, errCheckInStatusMissing) {
		return nil
	}
	if err != nil || statusTypeID != checkedInID {
		return err
	}
	booking, err := s.readBooking(ctx, reservationID)
	if err != nil {
		return err
	}
	return s.checkDay(*booking)
}

// OwnerMessages готовит сообщения о заезде гостя всем собственникам апартамента брони.
// Пустой список — у апартамента нет собственников.
func (s *ServiceCheckIn) OwnerMessages(ctx context.Context, reservationID int) ([]entities.OwnerMessage, error) {
	booking, err := s.readBooking(ctx, reservationID)
	if err != nil {
		return nil, err
	}
	owners, err := s.storage.ReadApartmentOwners(ctx, booking.Reservation.RoomNumber)
	if err != nil {
		return nil, err
	}

	messages := make([]entities.OwnerMessage, 0, len(owners))
	for _, owner := range owners {
		text := checkInMessageText(owner, *booking)
		messages = append(messages, entities.OwnerMessage{
			UserID: owner.UserID,
			Name:   owner.Name,
			Phone:  owner.Phone,
			Text:   text,
			URL:    whatsAppURL(owner.Phone, text),
		})
	}
	return messages, nil
}

func (s *ServiceCheckIn) readBooking(ctx context.Context, reservationID int) (*entities.Booking, error) {
	booking, err := s.storage.ReadBookingByReservationID(ctx, reservationID)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, erro.ErrNotFound
	}
	return booking, nil
}

func (s *ServiceCheckIn) checkedInStatusTypeID(ctx context.Context) (int, error) {
	id, found, err := s.storage.ReadStatusTypeIDByCode(ctx, entities.StatusCodeGuestCheckedIn)
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, errCheckInStatusMissing
	}
	return id, nil
}

// checkDay — заезд можно отметить начиная с дня заезда (по часовому поясу объектов).
func (s *ServiceCheckIn) checkDay(b entities.Booking) error {
	day := calendarDay(checkInTime(b))
	now := s.now().In(s.loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if today.Before(day) {
		return erro.NewValidation("Отметить заезд можно не раньше дня заезда — " + day.Format("02.01.2006"))
	}
	return nil
}

// checkInTime — фактический заезд, а если он не заполнен — заезд по брони.
// Время в базе хранится «как на часах» объекта, без часового пояса.
func checkInTime(b entities.Booking) time.Time {
	if !b.ReservationInfo.ActualCheckIn.IsZero() {
		return b.ReservationInfo.ActualCheckIn
	}
	return b.Reservation.CheckIn
}

func calendarDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// ownerSharePercent — доля собственника от цены брони.
const ownerSharePercent = 70

// checkInMessageText — текст сообщения собственнику. Строки с данными брони попадают в него,
// только если роль собственника видит соответствующие поля (доход — вместе с ценой).
func checkInMessageText(owner entities.ApartmentOwner, b entities.Booking) string {
	can := owner.Permissions.CanSeeBookingField
	r := b.Reservation
	fields := []struct {
		field, key, value string
	}{
		{entities.BookingFieldGuestName, "name", strings.TrimSpace(b.Guest.Name)},
		{entities.BookingFieldGuestPhone, "phone", strings.TrimSpace(b.Guest.Phone)},
		{entities.BookingFieldRoomNumber, "roomNumber", r.RoomNumber},
		{entities.BookingFieldCheckIn, "check_in", r.CheckIn.Format("2006-01-02")},
		{entities.BookingFieldCheckOut, "check_out", r.CheckOut.Format("2006-01-02")},
		{entities.BookingFieldPrice, "price", strconv.Itoa(r.Price)},
		{entities.BookingFieldAdult, "adult", strconv.Itoa(r.Adult)},
		{entities.BookingFieldChildren, "children", strconv.Itoa(r.Children)},
	}

	lines := []string{"Здравствуйте", "", "Гость заехал", ""}
	for _, f := range fields {
		if can(f.field) {
			lines = append(lines, f.key+" : "+f.value)
		}
	}
	if can(entities.BookingFieldPrice) {
		income := int(math.Round(float64(r.Price) * ownerSharePercent / 100))
		lines = append(lines, "", fmt.Sprintf("%d%% %d бат ваш доход", ownerSharePercent, income))
	}
	return strings.Join(lines, "\n")
}

// whatsAppURL — ссылка wa.me, открывающая чат с номером и готовым текстом.
// Пустая строка, если номер не похож на международный (8–15 цифр).
func whatsAppURL(phone, text string) string {
	var digits strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	number := strings.TrimPrefix(digits.String(), "00")
	if len(number) < 8 || len(number) > 15 {
		return ""
	}
	// QueryEscape кодирует пробел как «+», а WhatsApp ожидает %20
	return "https://wa.me/" + number + "?text=" + strings.ReplaceAll(url.QueryEscape(text), "+", "%20")
}
