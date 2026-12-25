package server

import (
	"awesomeProject/internal/entities"
	"awesomeProject/internal/erro"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// checkSettlementRequest готовит расчёт из запроса на сохранение брони: роль, которая его не видит,
// не может его и изменить; к брони, из которой переезжает гость, нужен доступ.
func (h *Handle) checkSettlementRequest(c *gin.Context, booking *entities.Booking) bool {
	if booking.Settlement == nil {
		return true
	}
	user, ok := mustCurrentUser(c)
	if !ok {
		return false
	}
	if !user.Permissions.CanSeeBookingField(entities.BookingFieldSettlement) {
		booking.Settlement = nil
		return true
	}
	from := booking.Settlement.MovedFromID
	return from == nil || h.requireReservation(c, *from)
}

// bookingSaveError отвечает на ошибку сохранения брони: понятные пользователю — 400 с текстом.
func bookingSaveError(c *gin.Context, err error) {
	var e *erro.Err
	if errors.As(err, &e) && e.Code == erro.CodeValidation {
		adminError(c, err)
		return
	}
	c.String(http.StatusInternalServerError, err.Error())
}
