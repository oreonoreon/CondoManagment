package services

import (
	"awesomeProject/internal/entities"
	"awesomeProject/internal/erro"
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

const maxAgentNameLength = 100

// saveSettlement проверяет и сохраняет комиссию агента и переезд брони reservation.
func (s *Service) saveSettlement(ctx context.Context, reservation entities.Reservation, settlement entities.Settlement) error {
	settlement.AgentName = strings.TrimSpace(settlement.AgentName)
	if settlement.Commission < 0 {
		return erro.NewValidation("Комиссия агента не может быть отрицательной")
	}
	if utf8.RuneCountInString(settlement.AgentName) > maxAgentNameLength {
		return erro.NewValidation("Слишком длинное имя агента")
	}
	if settlement.MovedFromID == nil {
		settlement.PaysSeparately = false
	} else if err := s.checkMove(ctx, reservation, *settlement.MovedFromID); err != nil {
		return err
	}

	err := s.storageReservation.SaveSettlement(ctx, reservation.Oid, settlement)
	if errors.Is(err, erro.ErrAlreadyExists) { // переезд из этой же брони успели записать параллельно
		return erro.NewValidation("Из выбранной брони уже записан другой переезд")
	}
	return err
}

// checkMove проверяет переезд из брони fromID в бронь to. Уже сохранённую связь не перепроверяет:
// иначе нельзя было бы сдвинуть день переезда, меняя даты двух броней по очереди.
func (s *Service) checkMove(ctx context.Context, to entities.Reservation, fromID int) error {
	if fromID == to.Oid {
		return erro.NewValidation("Нельзя переехать из брони в неё же")
	}
	from, err := s.storageReservation.ReadBookingByReservationID(ctx, fromID)
	if err != nil {
		return err
	}
	if from == nil {
		return erro.NewValidation("Бронь, из которой переезжает гость, не найдена")
	}
	if from.Settlement != nil && from.Settlement.MovedTo != nil {
		next := from.Settlement.MovedTo
		if next.ID == to.Oid {
			return nil
		}
		return erro.NewValidation("Из " + from.RoomNumber + " уже записан переезд в " + next.RoomNumber)
	}
	if !calendarDay(from.Reservation.CheckOut).Equal(calendarDay(to.CheckIn)) {
		return erro.NewValidation("Переезд должен быть в день выезда из " + from.RoomNumber + " — " +
			from.Reservation.CheckOut.Format("02.01.2006"))
	}
	return nil
}

// withDetails сохраняет расчёт, если он передан, и дополняет бронь статусами и суммой к оплате.
func (s *Service) withDetails(ctx context.Context, booking entities.Booking, settlement *entities.Settlement) (*entities.Booking, error) {
	if settlement != nil {
		if err := s.saveSettlement(ctx, booking.Reservation, *settlement); err != nil {
			return nil, err
		}
	}
	bookings := []entities.Booking{booking}
	if err := s.storageReservation.AttachDetails(ctx, bookings); err != nil {
		return nil, err
	}
	return &bookings[0], nil
}
