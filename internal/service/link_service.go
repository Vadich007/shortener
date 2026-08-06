package service

import (
	"context"
	"sync"
	"time"

	"github.com/Vadich007/shortener/internal/config"
	"github.com/Vadich007/shortener/internal/model"
	"github.com/Vadich007/shortener/internal/repository"
	"github.com/Vadich007/shortener/pkg/shorter"
)

type deleteTask struct {
	userID   int
	shortURL string
}

// LinkService — конкретная реализация Service, опирающаяся на LinkRepository.
type LinkService struct {
	repository repository.LinkRepository
	conf       config.Config
	basePrefix string
	deleteCh   chan deleteTask
	wg         sync.WaitGroup
	done       chan struct{}
	stop       chan struct{}
}

// NewLinkService создаёт LinkService и запускает фоновый воркер для обработки удалений.
func NewLinkService(ctx context.Context, r repository.LinkRepository, conf config.Config) *LinkService {
	s := &LinkService{
		repository: r,
		conf:       conf,
		basePrefix: conf.BaseURL + "/",
		deleteCh:   make(chan deleteTask, 1024),
		done:       make(chan struct{}),
		stop:       make(chan struct{}),
	}
	go s.flushDeletes(ctx)
	return s
}

// Shutdown блокируется до полного завершения фонового воркера удаления,
// гарантируя, что все накопленные, но ещё не сохранённые изменения будут
// записаны в хранилище перед остановкой сервиса.
func (s *LinkService) Shutdown() {
	<-s.done
}

// GetLink возвращает оригинальный URL, хранящийся под заданным коротким идентификатором.
func (s *LinkService) GetLink(shortedLink string) (string, error) {
	return s.repository.GetLink(shortedLink)
}

// AddLink сокращает originalLink, сохраняет запись для userID и возвращает полный короткий URL.
func (s *LinkService) AddLink(originalLink string, userID int) (string, error) {
	shortedLink := shorter.Shorten(originalLink)
	return s.basePrefix + shortedLink, s.repository.AddLink(shortedLink, originalLink, userID)
}

// PingDB делегирует проверку доступности хранилища репозиторию.
func (s *LinkService) PingDB() error {
	return s.repository.PingDB()
}

// AddLinksBatch сокращает и сохраняет несколько URL, возвращая короткие ссылки в том же порядке.
func (s *LinkService) AddLinksBatch(request []model.BatchRecordRequest, userID int) ([]model.BatchRecordResponse, error) {
	m := make(map[string]string, len(request))
	response := make([]model.BatchRecordResponse, 0, len(request))

	for _, originalRecord := range request {
		shortedLink := shorter.Shorten(originalRecord.OriginalURL)
		m[originalRecord.CorrelationID] = shortedLink
		response = append(response, model.BatchRecordResponse{
			CorrelationID: originalRecord.CorrelationID,
			ShortedURL:    s.basePrefix + shortedLink,
		})
	}

	return response, s.repository.AddLinksBatch(request, m, userID)
}

// GetUserUrls возвращает все не удалённые ссылки пользователя userID с абсолютными короткими URL.
func (s *LinkService) GetUserUrls(userID int) ([]model.UserURLResponse, error) {
	records, err := s.repository.GetUserUrls(userID)
	if err != nil {
		return nil, err
	}
	for i := range records {
		records[i].ShortURL = s.basePrefix + records[i].ShortURL
	}
	return records, nil
}

// GetStats делегирует репозиторию сбор статистики сервиса.
func (s *LinkService) GetStats() (model.StatsResponse, error) {
	return s.repository.GetStats()
}

// DeleteURLs принимает список коротких идентификаторов и асинхронно помечает их удалёнными.
// Каждый запрос порождает горутину, которая проталкивает задачи в общий deleteCh (паттерн fanIn).
// Горутина регистрируется в wg, чтобы при остановке сервиса можно было дождаться её завершения.
func (s *LinkService) DeleteURLs(userID int, shortURLs []string) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for _, u := range shortURLs {
			select {
			case s.deleteCh <- deleteTask{userID: userID, shortURL: u}:
			case <-s.stop:
				return
			}
		}
	}()
}

// flushDeletes — единственный потребитель deleteCh. Накапливает задачи и батчами отправляет в репозиторий.
// При отмене ctx воркер дожидается завершения всех горутин-отправителей (wg.Wait), забирает всё,
// что осталось в канале, и сбрасывает накопленный батч в хранилище перед выходом, не теряя данные.
func (s *LinkService) flushDeletes(ctx context.Context) {
	defer close(s.done)

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	var batch []deleteTask
	for {
		select {
		case <-ctx.Done():
			close(s.stop)
			s.wg.Wait()
			batch = append(batch, drainDeleteCh(s.deleteCh)...)
			s.flushBatch(batch)
			return
		case task := <-s.deleteCh:
			batch = append(batch, task)
		case <-ticker.C:
			if len(batch) == 0 {
				continue
			}
			s.flushBatch(batch)
			batch = batch[:0]
		}
	}
}

// drainDeleteCh неблокирующе вычитывает из канала все накопившиеся задачи.
func drainDeleteCh(ch chan deleteTask) []deleteTask {
	var tasks []deleteTask
	for {
		select {
		case t := <-ch:
			tasks = append(tasks, t)
		default:
			return tasks
		}
	}
}

// flushBatch группирует задачи по пользователю и сохраняет их в репозитории.
func (s *LinkService) flushBatch(batch []deleteTask) {
	if len(batch) == 0 {
		return
	}
	byUser := make(map[int][]string)
	for _, t := range batch {
		byUser[t.userID] = append(byUser[t.userID], t.shortURL)
	}
	for uid, urls := range byUser {
		s.repository.DeleteURLsBatch(uid, urls)
	}
}
