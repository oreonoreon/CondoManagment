-- +migrate Up

-- Отметка «Гость заехал» во вкладке «Сегодня» и сообщение собственнику в WhatsApp.
--   checkin.mark          — кнопка «Гость заехал» (ставит статус guest_checked_in не раньше дня заезда)
--   checkin.notify_owner  — после отметки открыть WhatsApp с готовым сообщением собственнику
-- Кнопку получают роли, у которых уже есть вкладка «Сегодня»; сообщение собственнику — только admin,
-- остальным ролям его можно выдать в админке.

INSERT INTO role_permissions (role, permission)
SELECT DISTINCT role, 'checkin.mark' FROM role_permissions WHERE permission = 'today.read'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role, permission)
SELECT name, 'checkin.notify_owner' FROM roles WHERE name = 'admin'
ON CONFLICT DO NOTHING;

-- +migrate Down

DELETE FROM role_permissions WHERE permission IN ('checkin.mark', 'checkin.notify_owner');
