// Package service содержит бизнес-логику сервиса сокращения URL.
package service

import "github.com/Vadich007/shortener/internal/model"

// Service — интерфейс прикладных сценариев использования сервиса сокращения URL.
type Service interface {
	// GetLink возвращает оригинальный URL по короткому идентификатору.
	GetLink(shortedLink string) (string, error)
	// AddLink сокращает originalLink и сохраняет запись для userID.
	AddLink(originalLink string, userID int) (string, error)
	// PingDB проверяет доступность backend-хранилища.
	PingDB() error
	// AddLinksBatch сокращает и сохраняет несколько URL за один вызов.
	AddLinksBatch(request []model.BatchRecordRequest, userID int) ([]model.BatchRecordResponse, error)
	// GetUserUrls возвращает все не удалённые короткие ссылки пользователя.
	GetUserUrls(userID int) ([]model.UserURLResponse, error)
	// DeleteURLs асинхронно помечает указанные короткие ссылки удалёнными для userID.
	DeleteURLs(userID int, shortURLs []string)
	// GetStats возвращает количество сокращённых URL и количество пользователей в сервисе.
	GetStats() (model.StatsResponse, error)
}
