-- +migrate Up

-- Расчёт с гостем сверх обычной брони: комиссия агента и переезд между апартаментами.
-- Отдельная таблица, а не колонки reservations: их старый код читает через SELECT *.
--   commission      — комиссия агента; в цену брони (reservations.price) не входит
--   moved_from_id   — гость переезжает сюда из этой брони; из одной брони — не больше одного переезда
--   pays_separately — за эту бронь гость платит при переезде, а не вместе с предыдущей

CREATE TABLE reservation_settlement (
    reservation_id  INT PRIMARY KEY REFERENCES reservations(id) ON DELETE CASCADE,
    commission      INT          NOT NULL DEFAULT 0 CHECK (commission >= 0),
    agent_name      VARCHAR(100) NOT NULL DEFAULT '',
    moved_from_id   INT CONSTRAINT reservation_settlement_moved_from_key UNIQUE
                        REFERENCES reservations(id) ON DELETE SET NULL,
    pays_separately BOOLEAN      NOT NULL DEFAULT FALSE,
    CONSTRAINT reservation_settlement_not_self CHECK (moved_from_id <> reservation_id)
);

-- Расчёт видят роли, которым уже видна оплата при заезде (роли с booking.field.all — и так).
INSERT INTO role_permissions (role, permission)
SELECT role, 'booking.field.settlement' FROM role_permissions WHERE permission = 'booking.field.reservation_info'
ON CONFLICT DO NOTHING;

-- +migrate Down

DELETE FROM role_permissions WHERE permission = 'booking.field.settlement';
DROP TABLE reservation_settlement;
