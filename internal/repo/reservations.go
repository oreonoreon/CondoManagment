package repo

import (
	"awesomeProject/internal/entities"
	"awesomeProject/internal/erro"
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"time"
)

func (db *Repository) GetReservationByID(ctx context.Context, id int) (*entities.Reservation, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	reservation := new(entities.Reservation)
	query := "Select * FROM Reservations WHERE id=$1"
	dbRow := runner.QueryRowContext(ctx, query, id)
	err := dbRow.Scan(
		&reservation.Oid,
		&reservation.RoomNumber,
		&reservation.GuestID,
		&reservation.CheckIn,
		&reservation.CheckOut,
		&reservation.Price,
		&reservation.CleaningPrice,
		&reservation.ElectricityAndWaterPayment,
		&reservation.Adult,
		&reservation.Children,
		&reservation.Description,
		&reservation.Days,
		&reservation.PriceForOneNight,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return reservation, nil
}

func (db *Repository) Delete(ctx context.Context, id int) (*entities.Reservation, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	reservation := new(entities.Reservation)
	query := "DELETE FROM Reservations WHERE id=$1 Returning *"
	dbRow := runner.QueryRowContext(ctx, query, id)
	err := dbRow.Scan(
		&reservation.Oid,
		&reservation.RoomNumber,
		&reservation.GuestID,
		&reservation.CheckIn,
		&reservation.CheckOut,
		&reservation.Price,
		&reservation.CleaningPrice,
		&reservation.ElectricityAndWaterPayment,
		&reservation.Adult,
		&reservation.Children,
		&reservation.Description,
		&reservation.Days,
		&reservation.PriceForOneNight,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return reservation, nil
}

func (db *Repository) Create(ctx context.Context, r entities.Reservation) (*entities.Reservation, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	reservation := new(entities.Reservation)

	query := "INSERT INTO Reservations (" +
		"room_number," +
		" guest_id," +
		" check_in," +
		" check_out," +
		"price," +
		"cleaning_price," +
		"electricity_and_water_payment," +
		"adult," +
		"children," +
		"description," +
		"days," +
		"price_for_night" +
		") " +
		"VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) Returning *"

	queryContext := runner.QueryRowContext(
		ctx,
		query,
		r.RoomNumber,
		r.GuestID,
		r.CheckIn,
		r.CheckOut,
		r.Price,
		r.CleaningPrice,
		r.ElectricityAndWaterPayment,
		r.Adult,
		r.Children,
		r.Description,
		r.Days,
		r.PriceForOneNight,
	)

	err := queryContext.Scan(
		&reservation.Oid,
		&reservation.RoomNumber,
		&reservation.GuestID,
		&reservation.CheckIn,
		&reservation.CheckOut,
		&reservation.Price,
		&reservation.CleaningPrice,
		&reservation.ElectricityAndWaterPayment,
		&reservation.Adult,
		&reservation.Children,
		&reservation.Description,
		&reservation.Days,
		&reservation.PriceForOneNight,
	)
	if err != nil {
		return nil, err
	}

	return reservation, nil
}

func (db *Repository) Read(ctx context.Context, checkin, checkout string) ([]entities.Reservation, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	reservations := make([]entities.Reservation, 0, 0)
	queryContext, err := runner.QueryContext(ctx,
		"Select * from Reservations where (check_in, check_out) OVERLAPS ($1, $2)",
		checkin, checkout)
	if err != nil {
		return nil, err
	}
	defer queryContext.Close()

	for queryContext.Next() {
		var reservation entities.Reservation
		err = queryContext.Scan(&reservation.Oid, &reservation.RoomNumber, &reservation.GuestID, &reservation.CheckIn, &reservation.CheckOut)
		if err != nil {
			return nil, err
		}
		reservations = append(reservations, reservation)
	}

	return reservations, nil
}

func (db *Repository) ReadALLByRoomNumber(ctx context.Context, roomNumber string) ([]entities.Reservation, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	reservations := make([]entities.Reservation, 0, 0)
	queryContext, err := runner.QueryContext(ctx,
		"Select * from Reservations where room_number=$1 ORDER BY check_in",
		roomNumber)
	if err != nil {
		return nil, err
	}
	defer queryContext.Close()

	for queryContext.Next() {
		var reservation entities.Reservation
		err = queryContext.Scan(
			&reservation.Oid,
			&reservation.RoomNumber,
			&reservation.GuestID,
			&reservation.CheckIn,
			&reservation.CheckOut,
			&reservation.Price,
			&reservation.CleaningPrice,
			&reservation.ElectricityAndWaterPayment,
			&reservation.Adult,
			&reservation.Children,
			&reservation.Description,
			&reservation.Days,
			&reservation.PriceForOneNight,
		)
		if err != nil {
			return nil, err
		}
		reservations = append(reservations, reservation)
	}

	return reservations, nil
}

func (db *Repository) ReadWithRoomNumber(ctx context.Context, roomNumber string, checkin, checkout time.Time) ([]entities.Reservation, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	reservations := make([]entities.Reservation, 0, 0)
	queryContext, err := runner.QueryContext(ctx,
		"Select * from Reservations where (check_in, check_out) OVERLAPS ($1, $2) AND room_number=$3 ORDER BY check_in",
		checkin, checkout, roomNumber)
	if err != nil {
		return nil, err
	}
	defer queryContext.Close()

	for queryContext.Next() {
		var reservation entities.Reservation
		err = queryContext.Scan(
			&reservation.Oid,
			&reservation.RoomNumber,
			&reservation.GuestID,
			&reservation.CheckIn,
			&reservation.CheckOut,
			&reservation.Price,
			&reservation.CleaningPrice,
			&reservation.ElectricityAndWaterPayment,
			&reservation.Adult,
			&reservation.Children,
			&reservation.Description,
			&reservation.Days,
			&reservation.PriceForOneNight,
		)
		if err != nil {
			return nil, err
		}
		reservations = append(reservations, reservation)
	}

	return reservations, nil
}

func (db *Repository) UpdateReservation(ctx context.Context, r entities.Reservation) (*entities.Reservation, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	reservation := new(entities.Reservation)
	query := "UPDATE Reservations SET room_number=$2, guest_id=$3, check_in=$4, check_out=$5, price=$6, cleaning_price=$7,electricity_and_water_payment=$8,adult=$9,children=$10,description=$11, days=$12,price_for_night=$13 where id=$1 Returning *"
	queryContext := runner.QueryRowContext(ctx, query,
		r.Oid, r.RoomNumber, r.GuestID, r.CheckIn, r.CheckOut, r.Price, r.CleaningPrice, r.ElectricityAndWaterPayment, r.Adult, r.Children, r.Description, r.Days, r.PriceForOneNight)

	err := queryContext.Scan(
		&reservation.Oid,
		&reservation.RoomNumber,
		&reservation.GuestID,
		&reservation.CheckIn,
		&reservation.CheckOut,
		&reservation.Price,
		&reservation.CleaningPrice,
		&reservation.ElectricityAndWaterPayment,
		&reservation.Adult,
		&reservation.Children,
		&reservation.Description,
		&reservation.Days,
		&reservation.PriceForOneNight,
	)
	if err != nil {
		return nil, translatePQ(err)
	}
	return reservation, nil
}

func (db *Repository) FindBookingByGuestUUID(ctx context.Context, uuid uuid.UUID) ([]entities.Reservation, error) {
	return nil, nil
}

func (db *Repository) GetReservationsByCheckIn(ctx context.Context, date time.Time) ([]entities.Reservation, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	rows, err := runner.QueryContext(ctx,
		"SELECT * FROM reservations WHERE DATE(check_in) = $1 ORDER BY check_in",
		date.Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reservations := make([]entities.Reservation, 0)
	for rows.Next() {
		var r entities.Reservation
		if err := rows.Scan(
			&r.Oid, &r.RoomNumber, &r.GuestID,
			&r.CheckIn, &r.CheckOut, &r.Price, &r.CleaningPrice,
			&r.ElectricityAndWaterPayment, &r.Adult, &r.Children,
			&r.Description, &r.Days, &r.PriceForOneNight,
		); err != nil {
			return nil, err
		}
		reservations = append(reservations, r)
	}
	return reservations, rows.Err()
}

func (db *Repository) GetReservationsByCheckOut(ctx context.Context, date time.Time) ([]entities.Reservation, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	rows, err := runner.QueryContext(ctx,
		"SELECT * FROM reservations WHERE DATE(check_out) = $1 ORDER BY check_out",
		date.Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reservations := make([]entities.Reservation, 0)
	for rows.Next() {
		var r entities.Reservation
		if err := rows.Scan(
			&r.Oid, &r.RoomNumber, &r.GuestID,
			&r.CheckIn, &r.CheckOut, &r.Price, &r.CleaningPrice,
			&r.ElectricityAndWaterPayment, &r.Adult, &r.Children,
			&r.Description, &r.Days, &r.PriceForOneNight,
		); err != nil {
			return nil, err
		}
		reservations = append(reservations, r)
	}
	return reservations, rows.Err()
}

// bookingSelect — бронь вместе с гостем и reservation_info (порядок колонок — как в readBookings).
const bookingSelect = `
		SELECT
			r.id, r.room_number, r.guest_id, r.check_in, r.check_out, r.price,
			r.cleaning_price, r.electricity_and_water_payment, r.adult, r.children,
			r.description, r.days, r.price_for_night,
			g.guest_id, g.name, g.phone, g.description,
			ri.id, ri.reservation_id, ri.deposit, ri.deposit_currency, ri.prepayment,
			ri.payment_on_checkin, ri.actual_check_in, ri.actual_check_out
		FROM Reservations r
		JOIN Guests g ON r.guest_id = g.guest_id
		LEFT JOIN reservation_info ri ON r.id = ri.reservation_id`

// GetBookingsForRooms загружает все бронирования для списка комнат
// одним JOIN-запросом вместо N+1 запросов.
func (db *Repository) GetBookingsForRooms(ctx context.Context, roomNumbers []string) ([]entities.Booking, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	bookings, err := db.readBookings(ctx, runner, bookingSelect+`
		WHERE r.room_number = ANY($1)
		ORDER BY r.check_in`, pq.Array(roomNumbers))
	if err != nil {
		return nil, err
	}
	if err := db.attachDetails(ctx, runner, bookings); err != nil {
		return nil, err
	}
	return bookings, nil
}

// ReadBookingByReservationID возвращает бронь с гостем, reservation_info и активными статусами.
// nil, если брони нет.
func (db *Repository) ReadBookingByReservationID(ctx context.Context, reservationID int) (*entities.Booking, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	bookings, err := db.readBookings(ctx, runner, bookingSelect+` WHERE r.id = $1`, reservationID)
	if err != nil || len(bookings) == 0 {
		return nil, err
	}
	if err := db.attachDetails(ctx, runner, bookings); err != nil {
		return nil, err
	}
	return &bookings[0], nil
}

// AttachDetails подгружает в переданные брони активные статусы и расчёт с гостем.
func (db *Repository) AttachDetails(ctx context.Context, bookings []entities.Booking) error {
	return db.attachDetails(ctx, getRunner(ctx, db.PostgreSQL), bookings)
}

func (db *Repository) attachDetails(ctx context.Context, runner queryer, bookings []entities.Booking) error {
	if err := db.attachStatusesToBookings(ctx, runner, bookings); err != nil {
		return err
	}
	return db.attachSettlementsToBookings(ctx, runner, bookings)
}

// readBookings выполняет запрос на основе bookingSelect и сканирует брони.
func (db *Repository) readBookings(ctx context.Context, runner queryer, query string, args ...any) ([]entities.Booking, error) {
	rows, err := runner.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bookings := make([]entities.Booking, 0, 100)
	for rows.Next() {
		var b entities.Booking
		var gPhone sql.NullString
		var riID, riReservationID, riDeposit, riPrepayment, riPaymentOnCheckin sql.NullInt64
		var riDepositCurrency sql.NullString
		var riActualCheckIn, riActualCheckOut sql.NullTime

		if err := rows.Scan(
			&b.Reservation.Oid, &b.Reservation.RoomNumber, &b.Reservation.GuestID,
			&b.Reservation.CheckIn, &b.Reservation.CheckOut, &b.Reservation.Price,
			&b.Reservation.CleaningPrice, &b.Reservation.ElectricityAndWaterPayment,
			&b.Reservation.Adult, &b.Reservation.Children, &b.Reservation.Description,
			&b.Reservation.Days, &b.Reservation.PriceForOneNight,
			&b.Guest.GuestID, &b.Guest.Name, &gPhone, &b.Guest.Description,
			&riID, &riReservationID, &riDeposit, &riDepositCurrency,
			&riPrepayment, &riPaymentOnCheckin, &riActualCheckIn, &riActualCheckOut,
		); err != nil {
			return nil, err
		}

		if gPhone.Valid {
			b.Guest.Phone = gPhone.String
		}
		if riID.Valid {
			b.ReservationInfo = entities.ReservationInfo{
				ID:               int(riID.Int64),
				ReservationID:    int(riReservationID.Int64),
				Deposit:          int(riDeposit.Int64),
				DepositCurrency:  riDepositCurrency.String,
				Prepayment:       int(riPrepayment.Int64),
				PaymentOnCheckin: int(riPaymentOnCheckin.Int64),
				ActualCheckIn:    riActualCheckIn.Time,
				ActualCheckOut:   riActualCheckOut.Time,
			}
		}

		bookings = append(bookings, b)
	}
	return bookings, rows.Err()
}

// attachStatusesToBookings одним запросом подгружает активные статусы для всех переданных броней
// и раскладывает их по соответствующим Booking.Statuses (избегая N+1).
func (db *Repository) attachStatusesToBookings(ctx context.Context, runner queryer, bookings []entities.Booking) error {
	if len(bookings) == 0 {
		return nil
	}

	reservationIDs := make([]int, 0, len(bookings))
	for _, b := range bookings {
		reservationIDs = append(reservationIDs, b.Reservation.Oid)
	}

	query := `SELECT rs.id, rs.reservation_id, rs.status_type_id, rs.is_active, rs.set_by, rs.set_at, rs.removed_at,
			st.code, st.name, st.color
		FROM reservation_statuses rs
		JOIN status_types st ON st.id = rs.status_type_id
		WHERE rs.reservation_id = ANY($1) AND rs.is_active = TRUE
		ORDER BY st.sort_order`

	rows, err := runner.QueryContext(ctx, query, pq.Array(reservationIDs))
	if err != nil {
		return err
	}
	defer rows.Close()

	statusesByReservation := make(map[int][]entities.ReservationStatus)
	for rows.Next() {
		var rs entities.ReservationStatus
		var setBy sql.NullString
		var removedAt sql.NullTime
		if err := rows.Scan(
			&rs.ID, &rs.ReservationID, &rs.StatusTypeID, &rs.IsActive, &setBy, &rs.SetAt, &removedAt,
			&rs.StatusCode, &rs.StatusName, &rs.StatusColor,
		); err != nil {
			return err
		}
		if setBy.Valid {
			if id, err := parseUUID(setBy.String); err == nil {
				rs.SetBy = &id
			}
		}
		if removedAt.Valid {
			rs.RemovedAt = &removedAt.Time
		}
		statusesByReservation[rs.ReservationID] = append(statusesByReservation[rs.ReservationID], rs)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for i := range bookings {
		bookings[i].Statuses = statusesByReservation[bookings[i].Reservation.Oid]
	}
	return nil
}

// Ошибки Postgres → доменные
func translatePQ(err error) error {
	var pqe *pq.Error
	if errors.As(err, &pqe) {
		switch pqe.Code {
		case "23P01": // exclusion_violation (пересечение диапазонов)
			return erro.ErrMatchWithOtherBooking
		}
	}
	return err
}
