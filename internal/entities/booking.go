package entities

type Booking struct {
	Guest
	Reservation
	ReservationInfo ReservationInfo     `json:"reservation_info"`
	Statuses        []ReservationStatus `json:"statuses,omitempty"`
	// Settlement — комиссия, переезд и сумма к оплате. nil в запросе — не менять.
	Settlement *Settlement `json:"settlement,omitempty"`
}
