package env

import (
	"os"
)

type Env struct {
	ServerAddress   string
	GRPCAddress     string
	BaseURL         string
	FileStoragePath string
	DatabaseDsn     string
	SecretKey       string
	EnableHTTPS     string
	TrustedSubnet   string
	AuditFile       string
	AuditURL        string
	Config          string
}

func GetEnv() Env {
	return Env{
		ServerAddress:   os.Getenv("SERVER_ADDRESS"),
		GRPCAddress:     os.Getenv("GRPC_ADDRESS"),
		BaseURL:         os.Getenv("BASE_URL"),
		FileStoragePath: os.Getenv("FILE_STORAGE_PATH"),
		DatabaseDsn:     os.Getenv("DATABASE_DSN"),
		SecretKey:       os.Getenv("SECRET_KEY"),
		EnableHTTPS:     os.Getenv("ENABLE_HTTPS"),
		TrustedSubnet:   os.Getenv("TRUSTED_SUBNET"),
		AuditFile:       os.Getenv("AUDIT_FILE"),
		AuditURL:        os.Getenv("AUDIT_URL"),
		Config:          os.Getenv("CONFIG"),
	}
}
