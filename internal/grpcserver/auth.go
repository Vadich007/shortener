package grpcserver

import (
	"context"
	"strings"

	"github.com/Vadich007/shortener/internal/model"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type contextKey string

const userIDKey contextKey = "userID"

// AuthMetadataKey — ключ metadata, в котором клиент передаёт JWT-токен.
const AuthMetadataKey = "authorization"

// bearerPrefix — необязательный префикс схемы авторизации в значении metadata.
const bearerPrefix = "Bearer "

// AuthInterceptor обеспечивает JWT-аутентификацию gRPC-вызовов через metadata.
type AuthInterceptor struct {
	SecretKey string
}

// Handle возвращает unary-интерцептор, который аутентифицирует вызов
// и сохраняет идентификатор пользователя в контексте обработчика.
func (i AuthInterceptor) Handle(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	var userID int

	if token, ok := tokenFromMetadata(ctx); ok {
		parsedUserID, err := model.GetUserID(token, i.SecretKey)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization token")
		}
		userID = parsedUserID
	} else {
		userID = model.GenerateUserID()

		tokenString, err := model.BuildJWTString(userID, i.SecretKey)
		if err != nil {
			return nil, status.Error(codes.Internal, "failed to issue authorization token")
		}

		if err := grpc.SetHeader(ctx, metadata.Pairs(AuthMetadataKey, tokenString)); err != nil {
			return nil, status.Error(codes.Internal, "failed to send authorization token")
		}
	}

	return handler(ContextWithUserID(ctx, userID), req)
}

// tokenFromMetadata извлекает JWT-токен из входящей metadata запроса,
// отбрасывая необязательный префикс "Bearer ".
func tokenFromMetadata(ctx context.Context) (string, bool) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", false
	}

	values := md.Get(AuthMetadataKey)
	if len(values) == 0 {
		return "", false
	}

	token := strings.TrimSpace(strings.TrimPrefix(values[0], bearerPrefix))
	if token == "" {
		return "", false
	}

	return token, true
}

// GetUserIDFromContext извлекает идентификатор аутентифицированного пользователя из ctx.
// Возвращает false, если значение не установлено.
func GetUserIDFromContext(ctx context.Context) (int, bool) {
	userID, ok := ctx.Value(userIDKey).(int)
	return userID, ok
}

// ContextWithUserID возвращает новый ctx с записанным идентификатором пользователя.
func ContextWithUserID(ctx context.Context, userID int) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}
