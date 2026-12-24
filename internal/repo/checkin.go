package repo

import (
	"awesomeProject/internal/entities"
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

// ReadApartmentOwners возвращает собственников апартамента: пользователей, которым апартамент
// выдан лично, с ролью, у которой есть apartments.assigned_only, — вместе с правами их роли.
func (db *Repository) ReadApartmentOwners(ctx context.Context, roomNumber string) ([]entities.ApartmentOwner, error) {
	runner := getRunner(ctx, db.PostgreSQL)
	rows, err := runner.QueryContext(ctx,
		`SELECT u.id, u.name, u.phone, rp.permission
		FROM apartment_access aa
		JOIN users u ON u.id = aa.user_id
		LEFT JOIN role_permissions rp ON rp.role = u.role
		WHERE aa.room_number = $1
		  AND EXISTS (SELECT 1 FROM role_permissions o WHERE o.role = u.role AND o.permission = $2)
		ORDER BY u.name, u.id`,
		roomNumber, entities.PermApartmentsAssignedOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	owners := make([]entities.ApartmentOwner, 0)
	for rows.Next() {
		var id uuid.UUID
		var name, phone string
		var permission sql.NullString
		if err := rows.Scan(&id, &name, &phone, &permission); err != nil {
			return nil, err
		}
		if len(owners) == 0 || owners[len(owners)-1].UserID != id {
			owners = append(owners, entities.ApartmentOwner{UserID: id, Name: name, Phone: phone, Permissions: entities.NewPermissions()})
		}
		if permission.Valid {
			owners[len(owners)-1].Permissions[permission.String] = struct{}{}
		}
	}
	return owners, rows.Err()
}

// ReadStatusTypeIDByCode возвращает id типа статуса по коду. found=false, если такого нет.
func (db *Repository) ReadStatusTypeIDByCode(ctx context.Context, code string) (id int, found bool, err error) {
	runner := getRunner(ctx, db.PostgreSQL)
	err = runner.QueryRowContext(ctx, "SELECT id FROM status_types WHERE code = $1", code).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}
