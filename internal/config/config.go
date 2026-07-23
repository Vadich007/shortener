// Package config обеспечивает загрузку конфигурации из переменных окружения, флагов CLI и JSON-файла.
package config

import (
	"strconv"

	"github.com/Vadich007/shortener/internal/config/env"
	"github.com/Vadich007/shortener/internal/config/file"
	"github.com/Vadich007/shortener/internal/config/flags"
)

// Config содержит все параметры времени выполнения сервиса сокращения URL.
type Config struct {
	ServerAddress   string
	BaseURL         string
	FileStoragePath string
	DatabaseDsn     string
	SecretKey       string
	EnableHTTPS     bool
	AuditFile       string
	AuditURL        string
}

// GetConfig загружает конфигурацию из переменных окружения, флагов командной строки
// и JSON-файла конфигурации. Приоритет источников:
// переменные окружения > флаги командной строки > файл конфигурации > значения по умолчанию.
// Ошибка возвращается только если путь к файлу конфигурации задан, но файл
// не удалось прочитать или разобрать.
func GetConfig() (Config, error) {
	env := env.GetEnv()
	flag, flagSet := flags.ProcessingFlags()

	configPath := env.Config
	if configPath == "" {
		configPath = flag.Config
	}
	fileConf, err := file.GetFileConfig(configPath)
	if err != nil {
		return Config{}, err
	}

	serverAddress := env.ServerAddress
	if serverAddress == "" {
		if flagSet["a"] {
			serverAddress = flag.A
		} else if fileConf.ServerAddress != nil {
			serverAddress = *fileConf.ServerAddress
		} else {
			serverAddress = flag.A
		}
	}

	baseURL := env.BaseURL
	if baseURL == "" {
		if flagSet["b"] {
			baseURL = flag.B
		} else if fileConf.BaseURL != nil {
			baseURL = *fileConf.BaseURL
		} else {
			baseURL = flag.B
		}
	}

	fileStoragePath := env.FileStoragePath
	if fileStoragePath == "" {
		if flagSet["f"] {
			fileStoragePath = flag.F
		} else if fileConf.FileStoragePath != nil {
			fileStoragePath = *fileConf.FileStoragePath
		} else {
			fileStoragePath = flag.F
		}
	}

	databaseDsn := env.DatabaseDsn
	if databaseDsn == "" {
		if flagSet["d"] {
			databaseDsn = flag.D
		} else if fileConf.DatabaseDsn != nil {
			databaseDsn = *fileConf.DatabaseDsn
		} else {
			databaseDsn = flag.D
		}
	}

	secretKey := env.SecretKey
	if secretKey == "" {
		if flagSet["s"] {
			secretKey = flag.S
		} else if fileConf.SecretKey != nil {
			secretKey = *fileConf.SecretKey
		} else {
			secretKey = flag.S
		}
	}

	var enableHTTPS bool
	if parsed, err := strconv.ParseBool(env.EnableHTTPS); err == nil {
		enableHTTPS = parsed
	} else if flagSet["e"] {
		enableHTTPS = flag.E
	} else if fileConf.EnableHTTPS != nil {
		enableHTTPS = *fileConf.EnableHTTPS
	} else {
		enableHTTPS = flag.E
	}

	auditFile := env.AuditFile
	if auditFile == "" {
		if flagSet["audit-file"] {
			auditFile = flag.AuditFile
		} else if fileConf.AuditFile != nil {
			auditFile = *fileConf.AuditFile
		} else {
			auditFile = flag.AuditFile
		}
	}

	auditURL := env.AuditURL
	if auditURL == "" {
		if flagSet["audit-url"] {
			auditURL = flag.AuditURL
		} else if fileConf.AuditURL != nil {
			auditURL = *fileConf.AuditURL
		} else {
			auditURL = flag.AuditURL
		}
	}

	return Config{
		ServerAddress:   serverAddress,
		BaseURL:         baseURL,
		FileStoragePath: fileStoragePath,
		DatabaseDsn:     databaseDsn,
		SecretKey:       secretKey,
		EnableHTTPS:     enableHTTPS,
		AuditFile:       auditFile,
		AuditURL:        auditURL,
	}, nil
}
