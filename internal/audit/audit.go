// Package audit реализует аудит действий пользователей над URL-ссылками.
package audit

import "time"

// Action — тип пользовательского действия, фиксируемого в аудите.
type Action string

const (
	// ActionShorten регистрируется при сокращении URL.
	ActionShorten Action = "shorten"
	// ActionFollow регистрируется при переходе по короткой ссылке.
	ActionFollow Action = "follow"
)

// Event описывает одно зафиксированное действие пользователя.
type Event struct {
	Ts     int64  `json:"ts"`
	Action Action `json:"action"`
	UserID string `json:"user_id,omitempty"`
	URL    string `json:"url"`
}

// NewEvent создаёт Event с текущей Unix-меткой времени.
func NewEvent(action Action, userID, url string) Event {
	return Event{
		Ts:     time.Now().Unix(),
		Action: action,
		UserID: userID,
		URL:    url,
	}
}

// Observer реализуется типами, принимающими аудит-события.
type Observer interface {
	Notify(Event)
}

// Notifier рассылает аудит-события всем зарегистрированным наблюдателям.
type Notifier struct {
	observers []Observer
}

// NewNotifier создаёт Notifier, который будет транслировать события переданным наблюдателям.
func NewNotifier(observers ...Observer) *Notifier {
	return &Notifier{observers: observers}
}

// Notify передаёт событие каждому зарегистрированному наблюдателю.
func (n *Notifier) Notify(e Event) {
	for _, obs := range n.observers {
		obs.Notify(e)
	}
}
