// Package usecase содержит прикладные сценарии, общие для HTTP- и gRPC-хендлеров.
// Хендлеры обоих протоколов выступают тонкими фасадами над этим слоем и отвечают
// только за разбор запроса и трансляцию ошибок в коды своего протокола.
package usecase

import (
	"errors"
	"strconv"

	"github.com/Vadich007/shortener/internal/audit"
	"github.com/Vadich007/shortener/internal/model"
	"github.com/Vadich007/shortener/internal/service"
)

// LinkUseCase объединяет бизнес-логику сокращения ссылок с рассылкой аудит-событий.
type LinkUseCase struct {
	service  service.Service
	notifier *audit.Notifier
}

// NewLinkUseCase создаёт LinkUseCase с заданным сервисом и необязательным аудит-нотификатором.
func NewLinkUseCase(service service.Service, notifier *audit.Notifier) *LinkUseCase {
	return &LinkUseCase{service: service, notifier: notifier}
}

// ShortenURL сокращает originalURL от имени пользователя userID и фиксирует событие аудита.
// Если ссылка уже сохранена, возвращает существующий короткий URL вместе с
// *model.LinkAlreadyExistError — вызывающая сторона сама решает, как сообщить о дубликате.
func (u *LinkUseCase) ShortenURL(originalURL string, userID int) (string, error) {
	shortedLink, err := u.service.AddLink(originalURL, userID)
	if err != nil {
		var linkAlreadyExistError *model.LinkAlreadyExistError
		if errors.As(err, &linkAlreadyExistError) {
			return shortedLink, err
		}
		return "", err
	}

	u.notify(audit.ActionShorten, userID, originalURL)

	return shortedLink, nil
}

// ExpandURL возвращает оригинальный URL по короткому идентификатору
// и фиксирует событие перехода по ссылке.
func (u *LinkUseCase) ExpandURL(shortedLink string, userID int) (string, error) {
	originalLink, err := u.service.GetLink(shortedLink)
	if err != nil {
		return "", err
	}

	u.notify(audit.ActionFollow, userID, originalLink)

	return originalLink, nil
}

// ListUserURLs возвращает все не удалённые короткие ссылки пользователя userID.
func (u *LinkUseCase) ListUserURLs(userID int) ([]model.UserURLResponse, error) {
	return u.service.GetUserUrls(userID)
}

// notify рассылает событие аудита, если нотификатор задан.
func (u *LinkUseCase) notify(action audit.Action, userID int, url string) {
	if u.notifier == nil {
		return
	}
	u.notifier.Notify(audit.NewEvent(action, strconv.Itoa(userID), url))
}
