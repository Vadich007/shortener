// Package repository определяет интерфейс хранилища URL-записей.
package repository

import "github.com/Vadich007/shortener/internal/model"

// LinkRepository — интерфейс доступа к данным для работы с URL-записями.
type LinkRepository interface {
	// GetLink возвращает оригинальный URL по заданному короткому идентификатору.
	GetLink(string) (string, error)
	// AddLink сохраняет маппинг короткой ссылки на оригинальную для указанного пользователя.
	AddLink(shortedLink, originalLink string, userID int) error
	// PingDB проверяет доступность хранилища.
	PingDB() error
	// AddLinksBatch сохраняет несколько URL-маппингов в одной операции.
	AddLinksBatch(request []model.BatchRecordRequest, shortedMap map[string]string, userID int) error
	// GetUserUrls возвращает все не удалённые записи пользователя.
	GetUserUrls(userID int) ([]model.UserURLResponse, error)
	// DeleteURLsBatch мягко удаляет указанные короткие ссылки для заданного пользователя.
	DeleteURLsBatch(userID int, shortURLs []string) error
	// GetStats возвращает количество сокращённых URL и количество пользователей в сервисе.
	GetStats() (model.StatsResponse, error)
}
