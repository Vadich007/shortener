// Package config обеспечивает загрузку конфигурации из переменных окружения и флагов CLI.
package config

import (
	"github.com/Vadich007/shortener/internal/config/env"
	"github.com/Vadich007/shortener/internal/config/flags"
)

// Config содержит все параметры времени выполнения сервиса сокращения URL.
type Config struct {
	ServerAddress   string
	BaseURL         string
	FileStoragePath string
	DatabaseDsn     string
	SecretKey       string
	AuditFile       string
	AuditURL        string
}

// GetConfig загружает конфигурацию из переменных окружения и флагов командной строки.
// Переменные окружения имеют приоритет над флагами.
func GetConfig() Config {
	env := env.GetEnv()
	serverAddress := env.ServerAddress
	baseURL := env.BaseURL
	fileStoragePath := env.FileStoragePath
	databaseDsn := env.DatabaseDsn
	secretKey := env.SecretKey

	flag := flags.ProcessingFlags()

	if serverAddress == "" {
		serverAddress = flag.A
	}

	if baseURL == "" {
		baseURL = flag.B
	}

	if fileStoragePath == "" {
		fileStoragePath = flag.F
	}

	if databaseDsn == "" {
		databaseDsn = flag.D
	}

	if secretKey == "" {
		secretKey = flag.S
	}

	auditFile := env.AuditFile
	if auditFile == "" {
		auditFile = flag.AuditFile
	}

	auditURL := env.AuditURL
	if auditURL == "" {
		auditURL = flag.AuditURL
	}

	return Config{
		ServerAddress:   serverAddress,
		BaseURL:         baseURL,
		FileStoragePath: fileStoragePath,
		DatabaseDsn:     databaseDsn,
		SecretKey:       secretKey,
		AuditFile:       auditFile,
		AuditURL:        auditURL,
	}
}
