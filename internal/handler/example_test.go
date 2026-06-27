package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/Vadich007/shortener/internal/config"
	"github.com/Vadich007/shortener/internal/handler"
	"github.com/Vadich007/shortener/internal/handler/middleware"
	"github.com/Vadich007/shortener/internal/model"
	"github.com/Vadich007/shortener/internal/repository/memory"
	"github.com/Vadich007/shortener/internal/service"
	"github.com/go-chi/chi/v5"
)

func newTestHandler() (*handler.LinkHandler, service.Service) {
	conf := config.Config{
		ServerAddress: "localhost:8080",
		BaseURL:       "http://localhost:8080",
	}
	repo, _ := memory.NewMemoryLinkRepository()
	serv := service.NewLinkService(context.Background(), repo, conf)
	h := handler.NewLinkHandler(serv, nil)
	return h, serv
}

// ExampleLinkHandler_HandlePost демонстрирует сокращение URL через plain-text тело запроса.
func ExampleLinkHandler_HandlePost() {
	h, _ := newTestHandler()

	body := strings.NewReader("https://practicum.yandex.ru/")
	req := httptest.NewRequest(http.MethodPost, "/", body)
	req = req.WithContext(middleware.ContextWithUserID(req.Context(), 1))
	w := httptest.NewRecorder()

	h.HandlePost(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	fmt.Println(resp.StatusCode)
	// Output:
	// 201
}

// ExampleLinkHandler_HandlePostJSON демонстрирует сокращение URL через JSON-запрос.
func ExampleLinkHandler_HandlePostJSON() {
	h, _ := newTestHandler()

	reqBody := model.Request{URL: "https://practicum.yandex.ru/"}
	data, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.ContextWithUserID(req.Context(), 1))
	w := httptest.NewRecorder()

	h.HandlePostJSON(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	var result model.Response
	json.NewDecoder(resp.Body).Decode(&result)

	fmt.Println(resp.StatusCode)
	fmt.Println(resp.Header.Get("Content-Type"))
	// Output:
	// 201
	// application/json
}

// ExampleLinkHandler_HandleGet демонстрирует редирект по короткой ссылке.
func ExampleLinkHandler_HandleGet() {
	h, serv := newTestHandler()

	// Сначала добавляем оригинальный URL
	shortURL, _ := serv.AddLink("https://practicum.yandex.ru/", 1)
	// shortURL имеет вид "http://localhost:8080/<hash>"
	parts := strings.Split(shortURL, "/")
	shortKey := parts[len(parts)-1]

	r := chi.NewRouter()
	r.Get("/{shortedLink}", h.HandleGet)

	req := httptest.NewRequest(http.MethodGet, "/"+shortKey, nil)
	req = req.WithContext(middleware.ContextWithUserID(req.Context(), 1))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	fmt.Println(resp.StatusCode)
	fmt.Println(resp.Header.Get("Location"))
	// Output:
	// 307
	// https://practicum.yandex.ru/
}

// ExampleLinkHandler_Batch демонстрирует пакетное сокращение нескольких URL.
func ExampleLinkHandler_Batch() {
	h, _ := newTestHandler()

	reqBody := []model.BatchRecordRequest{
		{CorrelationID: "1", OriginalURL: "https://practicum.yandex.ru/"},
		{CorrelationID: "2", OriginalURL: "https://go.dev/"},
	}
	data, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/shorten/batch", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.ContextWithUserID(req.Context(), 1))
	w := httptest.NewRecorder()

	h.Batch(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	var result []model.BatchRecordResponse
	json.NewDecoder(resp.Body).Decode(&result)

	fmt.Println(resp.StatusCode)
	fmt.Println(len(result))
	// Output:
	// 201
	// 2
}

// ExampleLinkHandler_GetUserUrls демонстрирует получение всех ссылок пользователя.
func ExampleLinkHandler_GetUserUrls() {
	h, serv := newTestHandler()

	const userID = 42
	serv.AddLink("https://practicum.yandex.ru/", userID)

	req := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	req = req.WithContext(middleware.ContextWithUserID(req.Context(), userID))
	w := httptest.NewRecorder()

	h.GetUserUrls(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	var urls []model.UserURLResponse
	json.NewDecoder(resp.Body).Decode(&urls)

	fmt.Println(resp.StatusCode)
	fmt.Println(len(urls))
	fmt.Println(urls[0].OriginalURL)
	// Output:
	// 200
	// 1
	// https://practicum.yandex.ru/
}

// ExampleLinkHandler_DeleteUserUrls демонстрирует асинхронное удаление коротких ссылок.
func ExampleLinkHandler_DeleteUserUrls() {
	h, _ := newTestHandler()

	shortURLs := []string{"abc123", "def456"}
	data, _ := json.Marshal(shortURLs)

	req := httptest.NewRequest(http.MethodDelete, "/api/user/urls", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.ContextWithUserID(req.Context(), 1))
	w := httptest.NewRecorder()

	h.DeleteUserUrls(w, req)

	resp := w.Result()
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	fmt.Println(resp.StatusCode)
	// Output:
	// 202
}

// ExampleLinkHandler_PingDB демонстрирует проверку доступности хранилища.
func ExampleLinkHandler_PingDB() {
	h, _ := newTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()

	h.PingDB(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	fmt.Println(resp.StatusCode)
	// Output:
	// 200
}
