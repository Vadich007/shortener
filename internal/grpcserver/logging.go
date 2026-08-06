package grpcserver

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// LoggingInterceptor логирует метод, код ответа и длительность каждого gRPC-вызова.
type LoggingInterceptor struct {
	Sugar zap.SugaredLogger
}

// Handle возвращает unary-интерцептор, записывающий структурированную запись после вызова.
func (l LoggingInterceptor) Handle(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()

	resp, err := handler(ctx, req)

	l.Sugar.Infoln(
		"method", info.FullMethod,
		"code", status.Code(err),
		"duration", time.Since(start),
	)

	return resp, err
}
