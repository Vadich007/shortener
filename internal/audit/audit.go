package audit

import "time"

type Action string

const (
	ActionShorten Action = "shorten"
	ActionFollow  Action = "follow"
)

type Event struct {
	Ts     int64  `json:"ts"`
	Action Action `json:"action"`
	UserID string `json:"user_id,omitempty"`
	URL    string `json:"url"`
}

func NewEvent(action Action, userID, url string) Event {
	return Event{
		Ts:     time.Now().Unix(),
		Action: action,
		UserID: userID,
		URL:    url,
	}
}

type Observer interface {
	Notify(Event)
}

type Notifier struct {
	observers []Observer
}

func NewNotifier(observers ...Observer) *Notifier {
	return &Notifier{observers: observers}
}

func (n *Notifier) Notify(e Event) {
	for _, obs := range n.observers {
		obs.Notify(e)
	}
}
