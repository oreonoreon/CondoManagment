package server

import (
	"awesomeProject/internal/entities"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// MarkGuestCheckedIn POST /calendar/reservations/:id/check-in
// Ставит брони статус «Гость заехал» (не раньше дня заезда). В ответе — статусы брони
// (если роль их видит) и, при праве checkin.notify_owner, сообщения собственникам для WhatsApp.
func (h *Handle) MarkGuestCheckedIn(c *gin.Context) {
	user, ok := mustCurrentUser(c)
	if !ok {
		return
	}
	reservationID, ok := intParam(c, "id")
	if !ok || !h.requireReservation(c, reservationID) {
		return
	}

	booking, err := h.checkIn.MarkCheckedIn(c.Request.Context(), reservationID, user.ID)
	if err != nil {
		adminError(c, err)
		return
	}

	response := gin.H{}
	if user.Permissions.CanSeeBookingField(entities.BookingFieldStatuses) {
		statuses := booking.Statuses
		if statuses == nil {
			statuses = []entities.ReservationStatus{}
		}
		response["statuses"] = statuses
	}
	if user.Permissions.Has(entities.PermCheckInNotifyOwner) {
		// статус уже сохранён: ошибка подготовки сообщения не должна выглядеть как ошибка отметки
		messages, err := h.checkIn.OwnerMessages(c.Request.Context(), reservationID)
		if err != nil {
			zap.L().Error("MarkGuestCheckedIn: OwnerMessages", zap.Int("reservationID", reservationID), zap.Error(err))
			response["owner_messages_error"] = "Не удалось подготовить сообщение собственнику"
		} else {
			response["owner_messages"] = messages
		}
	}
	c.JSON(http.StatusOK, response)
}

// GetOwnerMessages GET /calendar/reservations/:id/owner-messages
// Сообщения о заезде гостя собственникам апартамента (ссылки wa.me с готовым текстом).
func (h *Handle) GetOwnerMessages(c *gin.Context) {
	reservationID, ok := intParam(c, "id")
	if !ok || !h.requireReservation(c, reservationID) {
		return
	}
	messages, err := h.checkIn.OwnerMessages(c.Request.Context(), reservationID)
	if err != nil {
		adminError(c, err)
		return
	}
	c.JSON(http.StatusOK, messages)
}
