package repo

import (
	"awesomeProject/internal/entities"
	"context"
	"database/sql"

	"github.com/lib/pq"
)

// SaveSettlement сохраняет условия расчёта брони.
func (db *Repository) SaveSettlement(ctx context.Context, reservationID int, s entities.Settlement) error {
	rows, err := getRunner(ctx, db.PostgreSQL).QueryContext(ctx,
		`INSERT INTO reservation_settlement (reservation_id, commission, agent_name, moved_from_id, pays_separately)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (reservation_id) DO UPDATE SET
			commission = EXCLUDED.commission, agent_name = EXCLUDED.agent_name,
			moved_from_id = EXCLUDED.moved_from_id, pays_separately = EXCLUDED.pays_separately`,
		reservationID, s.Commission, s.AgentName, s.MovedFromID, s.PaysSeparately)
	return translateAdminPQ(closeRows(rows, err))
}

// closeRows завершает запрос без результата: у queryer нет ExecContext.
func closeRows(rows *sql.Rows, err error) error {
	if err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	return rows.Err()
}

// attachSettlementsToBookings считает расчёт с гостем для всех переданных броней. Вместе с ними
// читаются остальные брони их цепочек переездов: сумма к оплате складывается по всей цепочке.
func (db *Repository) attachSettlementsToBookings(ctx context.Context, runner queryer, bookings []entities.Booking) error {
	if len(bookings) == 0 {
		return nil
	}
	ids := make([]int, 0, len(bookings))
	for _, b := range bookings {
		ids = append(ids, b.Reservation.Oid)
	}

	// UNION (не UNION ALL) убирает повторы, поэтому обход цепочки в обе стороны конечен
	rows, err := runner.QueryContext(ctx,
		`WITH RECURSIVE links AS (
			SELECT reservation_id AS id, moved_from_id AS linked FROM reservation_settlement WHERE moved_from_id IS NOT NULL
			UNION ALL
			SELECT moved_from_id, reservation_id FROM reservation_settlement WHERE moved_from_id IS NOT NULL
		), chain AS (
			SELECT unnest($1::int[]) AS id
			UNION
			SELECT l.linked FROM chain c JOIN links l ON l.id = c.id
		)
		SELECT r.id, r.room_number, r.check_in, r.check_out, COALESCE(ri.payment_on_checkin, 0),
			COALESCE(s.commission, 0), COALESCE(s.agent_name, ''),
			s.moved_from_id, COALESCE(s.pays_separately, FALSE)
		FROM chain c
		JOIN reservations r ON r.id = c.id
		LEFT JOIN reservation_info ri ON ri.reservation_id = r.id
		LEFT JOIN reservation_settlement s ON s.reservation_id = r.id`,
		pq.Array(ids))
	if err != nil {
		return err
	}
	defer rows.Close()

	chain := make([]entities.SettlementRow, 0, len(bookings))
	for rows.Next() {
		var row entities.SettlementRow
		var movedFrom sql.NullInt64
		s := &row.Settlement
		if err := rows.Scan(&row.ID, &row.RoomNumber, &row.CheckIn, &row.CheckOut, &row.Payment,
			&s.Commission, &s.AgentName, &movedFrom, &s.PaysSeparately); err != nil {
			return err
		}
		if movedFrom.Valid {
			id := int(movedFrom.Int64)
			s.MovedFromID = &id
		}
		chain = append(chain, row)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	settlements := entities.BuildSettlements(chain)
	for i := range bookings {
		bookings[i].Settlement = settlements[bookings[i].Reservation.Oid]
	}
	return nil
}
