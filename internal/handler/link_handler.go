package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Vadich007/shortener/internal/audit"
	"github.com/Vadich007/shortener/internal/handler/middleware"
	"github.com/Vadich007/shortener/internal/model"
	"github.com/Vadich007/shortener/internal/service"
	"github.com/go-chi/chi/v5"
)

// LinkHandler объединяет HTTP-хендлеры эндпоинтов сервиса сокращения URL.
type LinkHandler struct {
	service  service.Service
	notifier *audit.Notifier
}

// NewLinkHandler создаёт LinkHandler с заданным сервисом и необязательным аудит-нотификатором.
func NewLinkHandler(service service.Service, notifier *audit.Notifier) *LinkHandler {
	return &LinkHandler{service: service, notifier: notifier}
}

// HandleGet разрешает короткую ссылку и перенаправляет клиента на оригинальный URL (307).
// Возвращает 410 Gone, если ссылка удалена, или 400 Bad Request при прочих ошибках.
func (h *LinkHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	shortedLink := chi.URLParam(r, "shortedLink")
	originalLink, err := h.service.GetLink(shortedLink)
	if err != nil {
		var deletedErr *model.LinkDeletedError
		if errors.As(err, &deletedErr) {
			w.WriteHeader(http.StatusGone)
		} else {
			http.Error(w, "Bad request", http.StatusBadRequest)
		}
		return
	}
	userID, _ := middleware.GetUserIDFromContext(r.Context())
	if h.notifier != nil {
		h.notifier.Notify(audit.NewEvent(audit.ActionFollow, strconv.Itoa(userID), originalLink))
	}
	w.Header().Set("Location", originalLink)
	w.WriteHeader(http.StatusTemporaryRedirect)
}

// HandlePost принимает оригинальный URL в виде plain-text тела запроса и возвращает
// короткую ссылку с кодом 201. При дублировании возвращает 409 Conflict.
func (h *LinkHandler) HandlePost(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()
	bodyString := string(body)
	if bodyString == "" {
		http.Error(w, "Error", http.StatusBadRequest)
		return
	}
	userID, _ := middleware.GetUserIDFromContext(r.Context())
	shortedLink, err := h.service.AddLink(bodyString, userID)
	if err != nil {
		var linkAlreadyExistError *model.LinkAlreadyExistError
		if errors.As(err, &linkAlreadyExistError) {
			if h.notifier != nil {
				h.notifier.Notify(audit.NewEvent(audit.ActionShorten, strconv.Itoa(userID), bodyString))
			}
			w.WriteHeader(http.StatusConflict)
			w.Write([]byte(shortedLink))
		} else {
			http.Error(w, "Bad request", http.StatusBadRequest)
		}
		return
	}

	if h.notifier != nil {
		h.notifier.Notify(audit.NewEvent(audit.ActionShorten, strconv.Itoa(userID), bodyString))
	}
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortedLink))
}

// HandlePostJSON — JSON-вариант HandlePost.
// Ожидает Content-Type: application/json и тело {"url":"..."}.
// Возвращает {"result":"<короткий_url>"} с кодом 201 или 409 при дублировании.
func (h *LinkHandler) HandlePostJSON(w http.ResponseWriter, r *http.Request) {
	var req model.Request

	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Unprocessable entity", http.StatusUnprocessableEntity)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userID, _ := middleware.GetUserIDFromContext(r.Context())
	shortedLink, err := h.service.AddLink(req.URL, userID)

	resp := model.Response{
		Result: shortedLink,
	}

	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		var linkAlreadyExistError *model.LinkAlreadyExistError
		if errors.As(err, &linkAlreadyExistError) {
			if h.notifier != nil {
				h.notifier.Notify(audit.NewEvent(audit.ActionShorten, strconv.Itoa(userID), req.URL))
			}
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(resp)
		} else {
			http.Error(w, "Bad request", http.StatusBadRequest)
		}
		return
	}

	if h.notifier != nil {
		h.notifier.Notify(audit.NewEvent(audit.ActionShorten, strconv.Itoa(userID), req.URL))
	}
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
}

// PingDB проверяет доступность backend-хранилища и возвращает 200 или 500.
func (h *LinkHandler) PingDB(w http.ResponseWriter, r *http.Request) {
	if err := h.service.PingDB(); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Batch сокращает несколько URL в одном запросе и возвращает все короткие ссылки (201).
func (h *LinkHandler) Batch(w http.ResponseWriter, r *http.Request) {
	var req []model.BatchRecordRequest

	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Unprocessable entity", http.StatusUnprocessableEntity)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userID, _ := middleware.GetUserIDFromContext(r.Context())
	resp, err := h.service.AddLinksBatch(req, userID)

	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
}

// GetUserUrls возвращает все не удалённые короткие ссылки аутентифицированного пользователя
// (200 с JSON-массивом или 204, если ссылок нет).
func (h *LinkHandler) GetUserUrls(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.GetUserIDFromContext(r.Context())
	urls, err := h.service.GetUserUrls(userID)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if len(urls) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(urls)
}

// GetStats возвращает статистику сервиса: количество сокращённых URL и количество
// пользователей (200 с JSON-объектом) или 500 при ошибке доступа к хранилищу.
func (h *LinkHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetStats()
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(stats)
}

// DeleteUserUrls помечает переданные короткие ссылки удалёнными для аутентифицированного
// пользователя (202 Accepted). Удаление выполняется асинхронно.
func (h *LinkHandler) DeleteUserUrls(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Unprocessable entity", http.StatusUnprocessableEntity)
		return
	}

	var shortURLs []string
	if err := json.NewDecoder(r.Body).Decode(&shortURLs); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userID, _ := middleware.GetUserIDFromContext(r.Context())
	h.service.DeleteURLs(userID, shortURLs)

	w.WriteHeader(http.StatusAccepted)
}
