package audit

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// HTTPObserver отправляет аудит-события в виде JSON POST-запросов на удалённый URL.
type HTTPObserver struct {
	url string
}

// NewHTTPObserver создаёт HTTPObserver, отправляющий события POST-запросами на указанный url.
func NewHTTPObserver(url string) *HTTPObserver {
	return &HTTPObserver{url: url}
}

// Notify сериализует событие в JSON и отправляет его POST-запросом на настроенный URL.
func (h *HTTPObserver) Notify(e Event) {
	data, err := json.Marshal(e)
	if err != nil {
		return
	}

	resp, err := http.Post(h.url, "application/json", bytes.NewReader(data))
	if err != nil {
		return
	}
	resp.Body.Close()
}
