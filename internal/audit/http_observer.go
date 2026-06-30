package audit

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

const httpObserverTimeout = 5 * time.Second

// HTTPObserver отправляет аудит-события в виде JSON POST-запросов на удалённый URL.
type HTTPObserver struct {
	url    string
	client *http.Client
	events chan Event
}

// NewHTTPObserver создаёт HTTPObserver и запускает фоновую горутину обработки событий.
func NewHTTPObserver(url string) *HTTPObserver {
	h := &HTTPObserver{
		url:    url,
		client: &http.Client{Timeout: httpObserverTimeout},
		events: make(chan Event, 64),
	}
	go h.run()
	return h
}

func (h *HTTPObserver) run() {
	for e := range h.events {
		h.send(e)
	}
}

func (h *HTTPObserver) send(e Event) {
	data, err := json.Marshal(e)
	if err != nil {
		return
	}
	resp, err := h.client.Post(h.url, "application/json", bytes.NewReader(data))
	if err != nil {
		return
	}
	resp.Body.Close()
}

// Notify помещает событие в канал и немедленно возвращается.
func (h *HTTPObserver) Notify(e Event) {
	select {
	case h.events <- e:
	default:
	}
}

// Close завершает фоновую горутину, дождавшись обработки уже накопленных событий.
func (h *HTTPObserver) Close() {
	close(h.events)
}
