package entities

import "time"

// Settlement — расчёт с гостем: комиссия агента, переезд между апартаментами и сумма к оплате.
// В запросах учитываются только сохраняемые поля, остальные считает BuildSettlements.
type Settlement struct {
	Commission     int    `json:"commission"`      // комиссия агента, в цену брони не входит
	AgentName      string `json:"agent_name"`      // кому комиссия
	MovedFromID    *int   `json:"moved_from_id"`   // гость переезжает сюда из этой брони
	PaysSeparately bool   `json:"pays_separately"` // платит при переезде, а не вместе с предыдущей бронью

	MovedFrom *LinkedBooking `json:"moved_from,omitempty"`
	MovedTo   *LinkedBooking `json:"moved_to,omitempty"`
	// PaidWith — бронь, при заезде в которую гость платит и за эту; nil — платит при заезде сюда.
	PaidWith *LinkedBooking `json:"paid_with,omitempty"`
	// PaidRooms — за какие апартаменты гость платит при этом заезде (пусто, если есть PaidWith).
	PaidRooms []string `json:"paid_rooms,omitempty"`

	OurPayment      int    `json:"our_payment"`      // наша часть
	CommissionTotal int    `json:"commission_total"` // комиссия агента за все PaidRooms
	GuestPayment    int    `json:"guest_payment"`    // всего взять с гостя
	CommissionAgent string `json:"commission_agent"` // чья комиссия (может быть записана во второй брони)
}

// LinkedBooking — кратко о связанной брони.
type LinkedBooking struct {
	ID         int       `json:"id"`
	RoomNumber string    `json:"room_number"`
	CheckIn    time.Time `json:"check_in"`
	CheckOut   time.Time `json:"check_out"`
}

// SettlementRow — бронь и её сохранённые условия расчёта.
type SettlementRow struct {
	LinkedBooking
	Payment    int // reservation_info.payment_on_checkin
	Settlement Settlement
}

// BuildSettlements считает расчёт для каждой брони. rows должны содержать цепочки переездов целиком.
//
// Гость платит при первом заезде за всю цепочку, пока не встретится бронь с PaysSeparately:
// с неё начинается новая оплата.
func BuildSettlements(rows []SettlementRow) map[int]*Settlement {
	byID := make(map[int]*SettlementRow, len(rows))
	next := make(map[int]*SettlementRow, len(rows))
	for i := range rows {
		byID[rows[i].ID] = &rows[i]
	}
	for i := range rows {
		if from := rows[i].Settlement.MovedFromID; from != nil && byID[*from] != nil {
			next[*from] = &rows[i]
		}
	}

	result := make(map[int]*Settlement, len(rows))
	for i := range rows {
		row := &rows[i]
		s := row.Settlement
		if s.MovedFromID != nil {
			if prev := byID[*s.MovedFromID]; prev != nil {
				s.MovedFrom = linkTo(prev)
			}
		}
		if n := next[row.ID]; n != nil {
			s.MovedTo = linkTo(n)
		}

		payer := payerOf(row, byID)
		if payer != row {
			s.PaidWith = linkTo(payer)
		} else {
			seen := map[int]bool{}
			for r := row; r != nil && !seen[r.ID] && (r == row || !r.Settlement.PaysSeparately); r = next[r.ID] {
				seen[r.ID] = true
				s.PaidRooms = append(s.PaidRooms, r.RoomNumber)
				s.OurPayment += r.Payment
				s.CommissionTotal += r.Settlement.Commission
				if s.CommissionAgent == "" && r.Settlement.Commission > 0 {
					s.CommissionAgent = r.Settlement.AgentName
				}
			}
			s.GuestPayment = s.OurPayment + s.CommissionTotal
		}
		result[row.ID] = &s
	}
	return result
}

// payerOf — бронь, при заезде в которую гость платит за row. Циклов в данных быть не должно
// (их не даёт создать проверка дат), но от них защищает seen.
func payerOf(row *SettlementRow, byID map[int]*SettlementRow) *SettlementRow {
	seen := map[int]bool{row.ID: true}
	current := row
	for !current.Settlement.PaysSeparately && current.Settlement.MovedFromID != nil {
		prev := byID[*current.Settlement.MovedFromID]
		if prev == nil {
			break
		}
		if seen[prev.ID] {
			return row
		}
		seen[prev.ID] = true
		current = prev
	}
	return current
}

func linkTo(row *SettlementRow) *LinkedBooking {
	link := row.LinkedBooking
	return &link
}
