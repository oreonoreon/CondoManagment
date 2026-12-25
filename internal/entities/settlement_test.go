package entities

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func settlementRow(id int, room string, payment int, s Settlement) SettlementRow {
	return SettlementRow{LinkedBooking: LinkedBooking{ID: id, RoomNumber: room}, Payment: payment, Settlement: s}
}

func movedFrom(id int) *int { return &id }

func TestSettlementWithoutMove(t *testing.T) {
	s := BuildSettlements([]SettlementRow{
		settlementRow(1, "C314", 46000, Settlement{Commission: 10500, AgentName: "Кирилл"}),
		settlementRow(2, "B213", 9900, Settlement{}),
	})
	assert.Equal(t, 46000, s[1].OurPayment)
	assert.Equal(t, 56500, s[1].GuestPayment)
	assert.Equal(t, "Кирилл", s[1].CommissionAgent)
	assert.Nil(t, s[1].PaidWith)
	assert.Equal(t, 9900, s[2].GuestPayment)
}

// Брони 2005 и 2006: переезд C505 → F108, комиссия 6000.
func TestSettlementMovePaidAtFirstCheckIn(t *testing.T) {
	// комиссию могли записать и в первую бронь, и во вторую — сумма одна
	for _, commissionInFirst := range []bool{true, false} {
		first, second := Settlement{}, Settlement{MovedFromID: movedFrom(2005)}
		if commissionInFirst {
			first.Commission, first.AgentName = 6000, "Ирина"
		} else {
			second.Commission, second.AgentName = 6000, "Ирина"
		}
		s := BuildSettlements([]SettlementRow{
			settlementRow(2006, "F108", 47000, second),
			settlementRow(2005, "C505", 6100, first),
		})

		assert.Equal(t, 53100, s[2005].OurPayment)
		assert.Equal(t, 6000, s[2005].CommissionTotal)
		assert.Equal(t, 59100, s[2005].GuestPayment)
		assert.Equal(t, "Ирина", s[2005].CommissionAgent)
		assert.Equal(t, []string{"C505", "F108"}, s[2005].PaidRooms)
		assert.Equal(t, "F108", s[2005].MovedTo.RoomNumber)

		assert.Zero(t, s[2006].GuestPayment)
		assert.Equal(t, "C505", s[2006].PaidWith.RoomNumber)
		assert.Equal(t, "C505", s[2006].MovedFrom.RoomNumber)
	}
}

func TestSettlementPaysSeparatelyStartsNewPayment(t *testing.T) {
	s := BuildSettlements([]SettlementRow{
		settlementRow(1, "A", 100, Settlement{}),
		settlementRow(2, "B", 200, Settlement{MovedFromID: movedFrom(1)}),
		settlementRow(3, "C", 400, Settlement{MovedFromID: movedFrom(2), PaysSeparately: true, Commission: 50}),
		settlementRow(4, "D", 800, Settlement{MovedFromID: movedFrom(3)}),
	})
	assert.Equal(t, 300, s[1].GuestPayment)
	assert.Equal(t, 1, s[2].PaidWith.ID)
	assert.Equal(t, 1250, s[3].GuestPayment)
	assert.Nil(t, s[3].PaidWith)
	assert.Equal(t, "B", s[3].MovedFrom.RoomNumber)
	assert.Equal(t, 3, s[4].PaidWith.ID)
}

func TestSettlementSurvivesCycle(t *testing.T) {
	s := BuildSettlements([]SettlementRow{
		settlementRow(1, "A", 100, Settlement{MovedFromID: movedFrom(2)}),
		settlementRow(2, "B", 200, Settlement{MovedFromID: movedFrom(1)}),
	})
	assert.Len(t, s, 2)
}
