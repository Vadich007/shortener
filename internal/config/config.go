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
	GRPCAddress     string
	BaseURL         string
	FileStoragePath string
	DatabaseDsn     string
	SecretKey       string
	EnableHTTPS     bool
	TrustedSubnet   string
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
	flag, flagSet := flags.ParseFlags()

	configPath := env.Config
	if configPath == "" {
		configPath = flag.Config
	}
	fileConf, err := file.GetFileConfig(configPath)
	if err != nil {
		return Config{}, err
	}

	serverAddress := resolveString(env.ServerAddress, flag.A, flagSet["a"], fileConf.ServerAddress)
	grpcAddress := resolveString(env.GRPCAddress, flag.G, flagSet["g"], fileConf.GRPCAddress)
	baseURL := resolveString(env.BaseURL, flag.B, flagSet["b"], fileConf.BaseURL)
	fileStoragePath := resolveString(env.FileStoragePath, flag.F, flagSet["f"], fileConf.FileStoragePath)
	databaseDsn := resolveString(env.DatabaseDsn, flag.D, flagSet["d"], fileConf.DatabaseDsn)
	secretKey := resolveString(env.SecretKey, flag.S, flagSet["s"], fileConf.SecretKey)
	trustedSubnet := resolveString(env.TrustedSubnet, flag.T, flagSet["t"], fileConf.TrustedSubnet)
	auditFile := resolveString(env.AuditFile, flag.AuditFile, flagSet["audit-file"], fileConf.AuditFile)
	auditURL := resolveString(env.AuditURL, flag.AuditURL, flagSet["audit-url"], fileConf.AuditURL)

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

	return Config{
		ServerAddress:   serverAddress,
		GRPCAddress:     grpcAddress,
		BaseURL:         baseURL,
		FileStoragePath: fileStoragePath,
		DatabaseDsn:     databaseDsn,
		SecretKey:       secretKey,
		EnableHTTPS:     enableHTTPS,
		TrustedSubnet:   trustedSubnet,
		AuditFile:       auditFile,
		AuditURL:        auditURL,
	}, nil
}

// resolveString выбирает значение строкового параметра конфигурации согласно приоритету.
func resolveString(envValue, flagValue string, flagSet bool, fileValue *string) string {
	if envValue != "" {
		return envValue
	}
	if flagSet {
		return flagValue
	}
	if fileValue != nil {
		return *fileValue
	}
	return flagValue
}
