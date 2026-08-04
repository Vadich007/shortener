package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/Vadich007/shortener/internal/audit"
	"github.com/Vadich007/shortener/internal/config"
	"github.com/Vadich007/shortener/internal/handler"
	"github.com/Vadich007/shortener/internal/handler/middleware"
	"github.com/Vadich007/shortener/internal/repository/factory"
	"github.com/Vadich007/shortener/internal/service"
	"github.com/Vadich007/shortener/pkg/certgen"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// shutdownTimeout — максимальное время ожидания завершения незакрытых запросов при остановке сервера.
const shutdownTimeout = 30 * time.Second

var sugar zap.SugaredLogger

// Значения заполняются линкером через -ldflags при сборке.
var (
	buildVersion string
	buildDate    string
	buildCommit  string
)

// printBuildInfo выводит информацию о сборке в stdout, подставляя "N/A" для незаполненных значений.
func printBuildInfo() {
	printValueOrNA("Build version", buildVersion)
	printValueOrNA("Build date", buildDate)
	printValueOrNA("Build commit", buildCommit)
}

// printValueOrNA выводит строку "label: value", подставляя "N/A" вместо пустого value.
func printValueOrNA(label, value string) {
	if value == "" {
		value = "N/A"
	}
	fmt.Printf("%s: %s\n", label, value)
}

func main() {
	printBuildInfo()

	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	sugar = *logger.Sugar()
	conf, err := config.GetConfig()
	if err != nil {
		panic(err)
	}
	repo, err := factory.GetRepository(conf)
	if err != nil {
		panic(err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer cancel()

	serv := service.NewLinkService(ctx, repo, conf)

	var observers []audit.Observer
	if conf.AuditFile != "" {
		fileObs, err := audit.NewFileObserver(conf.AuditFile)
		if err != nil {
			sugar.Fatalw("не удалось открыть audit-файл", "error", err)
		}
		defer fileObs.Close()
		observers = append(observers, fileObs)
	}
	if conf.AuditURL != "" {
		httpObs := audit.NewHTTPObserver(conf.AuditURL)
		defer httpObs.Close()
		observers = append(observers, httpObs)
	}
	notifier := audit.NewNotifier(observers...)

	hand := handler.NewLinkHandler(serv, notifier)
	loggingMiddleware := middleware.LoggingMiddleware{Sugar: sugar}
	authMiddleware := middleware.AuthMiddleware{SecretKey: conf.SecretKey}
	trustedSubnetMiddleware, err := middleware.NewTrustedSubnetMiddleware(conf.TrustedSubnet)
	if err != nil {
		sugar.Fatalw(err.Error(), "event", "parse trusted subnet")
	}

	sugar.Infow(
		"Starting server",
		"addr", conf.ServerAddress,
	)

	r := chi.NewRouter()

	r.Use(loggingMiddleware.WithLogging)
	r.Use(middleware.WithCompress)
	r.Use(authMiddleware.Handle)

	r.Get("/{shortedLink}", hand.HandleGet)
	r.Get("/ping", hand.PingDB)
	r.Post("/", hand.HandlePost)
	r.Post("/api/shorten", hand.HandlePostJSON)
	r.Post("/api/shorten/batch", hand.Batch)
	r.Get("/api/user/urls", hand.GetUserUrls)
	r.Delete("/api/user/urls", hand.DeleteUserUrls)
	r.With(trustedSubnetMiddleware.Handle).Get("/api/internal/stats", hand.GetStats)

	server := &http.Server{
		Addr:    conf.ServerAddress,
		Handler: r,
	}

	if conf.EnableHTTPS {
		cert, err := certgen.GenerateSelfSignedCert()
		if err != nil {
			sugar.Fatalw(err.Error(), "event", "generate self-signed certificate")
		}
		server.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}}
	}

	serverErr := make(chan error, 1)
	go func() {
		if conf.EnableHTTPS {
			serverErr <- server.ListenAndServeTLS("", "")
		} else {
			serverErr <- server.ListenAndServe()
		}
	}()

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			sugar.Fatalw(err.Error(), "event", "start server")
		}
	case <-ctx.Done():
		sugar.Infow("stop signal received, server shutdown is starting")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			sugar.Errorw(err.Error(), "event", "shutdown server")
		}
	}

	// Дожидаемся сохранения всех накопленных, но ещё не записанных в хранилище данных.
	serv.Shutdown()

	sugar.Infow("shutdown server")
}
