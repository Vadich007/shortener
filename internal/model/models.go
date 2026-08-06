// Package model определяет доменные типы, используемые во всём приложении.
package model

// Request — тело JSON-запроса для эндпоинта POST /api/shorten.
type Request struct {
	URL string `json:"url"`
}

// Response — тело JSON-ответа эндпоинта POST /api/shorten.
type Response struct {
	Result string `json:"result"`
}

// StorageRecord представляет одну запись хранилища: маппинг короткой ссылки на оригинальную,
// с указанием владельца и флагом мягкого удаления.
type StorageRecord struct {
	ShortedURL  string `json:"shorted_url"`
	OriginalURL string `json:"original_url"`
	UserID      int    `json:"user_id"`
	DeletedFlag bool   `json:"is_deleted"`
}

// UserURLResponse — один элемент списка, возвращаемого GET /api/user/urls.
type UserURLResponse struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

// BatchRecordResponse — один элемент ответа POST /api/shorten/batch.
// CorrelationID совпадает со значением из соответствующего элемента запроса.
type BatchRecordResponse struct {
	CorrelationID string `json:"correlation_id"`
	ShortedURL    string `json:"short_url"`
}

// BatchRecordRequest — один элемент тела запроса POST /api/shorten/batch.
type BatchRecordRequest struct {
	CorrelationID string `json:"correlation_id"`
	OriginalURL   string `json:"original_url"`
}

// StatsResponse — тело JSON-ответа эндпоинта GET /api/internal/stats.
type StatsResponse struct {
	URLs  int `json:"urls"`
	Users int `json:"users"`
}
