// Package file обеспечивает загрузку конфигурации приложения из JSON-файла.
package file

import (
	"encoding/json"
	"os"
)

// FileConfig описывает параметры приложения, которые можно задать через JSON-файл конфигурации.
// EnableHTTPS — указатель, чтобы отличать отсутствие значения в файле от явного false.
type FileConfig struct {
	ServerAddress   *string `json:"server_address,omitempty"`
	GRPCAddress     *string `json:"grpc_address,omitempty"`
	BaseURL         *string `json:"base_url,omitempty"`
	FileStoragePath *string `json:"file_storage_path,omitempty"`
	DatabaseDsn     *string `json:"database_dsn,omitempty"`
	SecretKey       *string `json:"secret_key,omitempty"`
	TrustedSubnet   *string `json:"trusted_subnet,omitempty"`
	AuditFile       *string `json:"audit_file,omitempty"`
	AuditURL        *string `json:"audit_url,omitempty"`
	EnableHTTPS     *bool   `json:"enable_https,omitempty"`
}

// GetConfig читает и разбирает JSON-файл конфигурации по указанному пути.
// Если path пустой, возвращается нулевое значение Config без ошибки.
func GetFileConfig(path string) (FileConfig, error) {
	var cfg FileConfig
	if path == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}
