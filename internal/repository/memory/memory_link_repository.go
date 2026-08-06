package memory

import (
	"errors"
	"sync"

	"github.com/Vadich007/shortener/internal/model"
)

type MemoryLinkRepository struct {
	mu sync.RWMutex
	m  map[string]model.StorageRecord
}

func NewMemoryLinkRepository() (*MemoryLinkRepository, error) {
	return &MemoryLinkRepository{m: make(map[string]model.StorageRecord)}, nil
}

func (r *MemoryLinkRepository) GetLink(shortedLink string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	record, exist := r.m[shortedLink]
	if !exist {
		return "", errors.New("link doesn't exist")
	}
	if record.DeletedFlag {
		return "", model.NewLinkDeletedError(shortedLink)
	}
	return record.OriginalURL, nil
}

func (r *MemoryLinkRepository) AddLink(shortedLink, originalLink string, userID int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exist := r.m[shortedLink]; exist {
		return model.NewLinkAlreadyExistError(shortedLink)
	}
	r.m[shortedLink] = model.StorageRecord{
		ShortedURL:  shortedLink,
		OriginalURL: originalLink,
		UserID:      userID,
	}
	return nil
}

func (r *MemoryLinkRepository) PingDB() error {
	return nil
}

func (r *MemoryLinkRepository) AddLinksBatch(request []model.BatchRecordRequest, shortedMap map[string]string, userID int) error {
	for _, record := range request {
		r.AddLink(shortedMap[record.CorrelationID], record.OriginalURL, userID)
	}
	return nil
}

func (r *MemoryLinkRepository) GetUserUrls(userID int) ([]model.UserURLResponse, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]model.UserURLResponse, 0, len(r.m))
	for _, record := range r.m {
		if record.UserID == userID && !record.DeletedFlag {
			result = append(result, model.UserURLResponse{
				ShortURL:    record.ShortedURL,
				OriginalURL: record.OriginalURL,
			})
		}
	}
	return result, nil
}

// GetStats возвращает количество не удалённых ссылок и количество уникальных пользователей.
func (r *MemoryLinkRepository) GetStats() (model.StatsResponse, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make(map[int]struct{})
	urls := 0
	for _, record := range r.m {
		if record.DeletedFlag {
			continue
		}
		urls++
		users[record.UserID] = struct{}{}
	}
	return model.StatsResponse{URLs: urls, Users: len(users)}, nil
}

func (r *MemoryLinkRepository) DeleteURLsBatch(userID int, shortURLs []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	toDelete := make(map[string]struct{}, len(shortURLs))
	for _, u := range shortURLs {
		toDelete[u] = struct{}{}
	}

	for key, record := range r.m {
		if record.UserID == userID {
			if _, ok := toDelete[key]; ok {
				record.DeletedFlag = true
				r.m[key] = record
			}
		}
	}
	return nil
}
