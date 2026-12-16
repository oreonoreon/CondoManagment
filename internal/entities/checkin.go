package entities

import "github.com/google/uuid"

// StatusCodeGuestCheckedIn — код статуса «Гость заехал» в status_types.
const StatusCodeGuestCheckedIn = "guest_checked_in"

// ApartmentOwner — собственник апартамента: пользователь, которому апартамент выдан лично,
// с ролью, у которой есть apartments.assigned_only. Permissions — права его роли:
// по ним решается, какие данные о госте попадут в сообщение.
type ApartmentOwner struct {
	UserID      uuid.UUID
	Name        string
	Phone       string
	Permissions Permissions
}

// OwnerMessage — готовое сообщение собственнику. URL — ссылка wa.me с текстом;
// пустой, если у собственника нет корректного номера телефона.
type OwnerMessage struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	Phone  string    `json:"phone"`
	Text   string    `json:"text"`
	URL    string    `json:"url,omitempty"`
}
