// Package factory выбирает реализацию LinkRepository в зависимости от конфигурации.
package factory

import (
	"github.com/Vadich007/shortener/internal/config"
	"github.com/Vadich007/shortener/internal/repository"
	file "github.com/Vadich007/shortener/internal/repository/file"
	"github.com/Vadich007/shortener/internal/repository/memory"
	"github.com/Vadich007/shortener/internal/repository/postgres"
)

// GetRepository возвращает реализацию LinkRepository в зависимости от конфигурации:
//   - Postgres — если задан DatabaseDsn;
//   - файловое хранилище — если задан FileStoragePath;
//   - хранилище в памяти — в остальных случаях.
func GetRepository(conf config.Config) (repository.LinkRepository, error) {
	if conf.DatabaseDsn != "" {
		return postgres.NewPostrgesLinkRepository(conf)
	} else if conf.FileStoragePath != "" {
		return file.NewFileLinkRepository(conf)
	}

	return memory.NewMemoryLinkRepository()
}
