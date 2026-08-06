package grpcserver

import (
	"context"
	"net"
	"testing"

	"github.com/Vadich007/shortener/internal/config"
	"github.com/Vadich007/shortener/internal/model"
	"github.com/Vadich007/shortener/internal/pb"
	"github.com/Vadich007/shortener/internal/repository/memory"
	"github.com/Vadich007/shortener/internal/service"
	"github.com/Vadich007/shortener/pkg/shorter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

const (
	testSecretKey = "secretkey"
	testBaseURL   = "http://localhost:8080"
)

func newTestClient(t *testing.T) pb.ShortenerServiceClient {
	t.Helper()

	conf := config.Config{BaseURL: testBaseURL, SecretKey: testSecretKey}
	repo, err := memory.NewMemoryLinkRepository()
	require.NoError(t, err)
	serv := service.NewLinkService(context.Background(), repo, conf)

	listener := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer(grpc.ChainUnaryInterceptor(AuthInterceptor{SecretKey: testSecretKey}.Handle))
	pb.RegisterShortenerServiceServer(srv, NewShortenerServer(serv, nil))

	go func() {
		_ = srv.Serve(listener)
	}()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		conn.Close()
	})

	return pb.NewShortenerServiceClient(conn)
}

func authContext(t *testing.T, userID int) context.Context {
	t.Helper()

	token, err := model.BuildJWTString(userID, testSecretKey)
	require.NoError(t, err)

	return metadata.AppendToOutgoingContext(context.Background(), AuthMetadataKey, token)
}

func TestShortenURL(t *testing.T) {
	client := newTestClient(t)

	resp, err := client.ShortenURL(authContext(t, 1), &pb.URLShortenRequest{Url: "https://practicum.yandex.ru"})
	require.NoError(t, err)
	assert.Equal(t, testBaseURL+"/"+shorter.Shorten("https://practicum.yandex.ru"), resp.GetResult())
}

func TestShortenURLEmptyArgument(t *testing.T) {
	client := newTestClient(t)

	_, err := client.ShortenURL(authContext(t, 1), &pb.URLShortenRequest{})
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestShortenURLAlreadyExists(t *testing.T) {
	client := newTestClient(t)
	ctx := authContext(t, 1)

	const originalURL = "https://practicum.yandex.ru"
	_, err := client.ShortenURL(ctx, &pb.URLShortenRequest{Url: originalURL})
	require.NoError(t, err)

	var trailer metadata.MD
	_, err = client.ShortenURL(ctx, &pb.URLShortenRequest{Url: originalURL}, grpc.Trailer(&trailer))
	assert.Equal(t, codes.AlreadyExists, status.Code(err))

	existing := trailer.Get(ExistingShortURLMetadataKey)
	require.Len(t, existing, 1)
	assert.Equal(t, testBaseURL+"/"+shorter.Shorten(originalURL), existing[0])
}

func TestExpandURL(t *testing.T) {
	client := newTestClient(t)
	ctx := authContext(t, 1)

	const originalURL = "https://practicum.yandex.ru"
	_, err := client.ShortenURL(ctx, &pb.URLShortenRequest{Url: originalURL})
	require.NoError(t, err)

	resp, err := client.ExpandURL(ctx, &pb.URLExpandRequest{Id: shorter.Shorten(originalURL)})
	require.NoError(t, err)
	assert.Equal(t, originalURL, resp.GetResult())
}

func TestExpandURLNotFound(t *testing.T) {
	client := newTestClient(t)

	_, err := client.ExpandURL(authContext(t, 1), &pb.URLExpandRequest{Id: "unknown"})
	assert.Equal(t, codes.NotFound, status.Code(err))
}

func TestListUserURLs(t *testing.T) {
	client := newTestClient(t)
	ctx := authContext(t, 42)

	const originalURL = "https://practicum.yandex.ru"
	_, err := client.ShortenURL(ctx, &pb.URLShortenRequest{Url: originalURL})
	require.NoError(t, err)

	resp, err := client.ListUserURLs(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.Len(t, resp.GetUrl(), 1)
	assert.Equal(t, originalURL, resp.GetUrl()[0].GetOriginalUrl())
	assert.Equal(t, testBaseURL+"/"+shorter.Shorten(originalURL), resp.GetUrl()[0].GetShortUrl())
}

func TestListUserURLsOfAnotherUser(t *testing.T) {
	client := newTestClient(t)

	_, err := client.ShortenURL(authContext(t, 42), &pb.URLShortenRequest{Url: "https://practicum.yandex.ru"})
	require.NoError(t, err)

	resp, err := client.ListUserURLs(authContext(t, 43), &emptypb.Empty{})
	require.NoError(t, err)
	assert.Empty(t, resp.GetUrl())
}

// TestAuthIssuesToken проверяет, что при отсутствии токена сервер создаёт пользователя
// и возвращает выданный токен в заголовочной metadata.
func TestAuthIssuesToken(t *testing.T) {
	client := newTestClient(t)

	var header metadata.MD
	_, err := client.ShortenURL(
		context.Background(),
		&pb.URLShortenRequest{Url: "https://practicum.yandex.ru"},
		grpc.Header(&header),
	)
	require.NoError(t, err)

	tokens := header.Get(AuthMetadataKey)
	require.Len(t, tokens, 1)

	userID, err := model.GetUserID(tokens[0], testSecretKey)
	require.NoError(t, err)
	assert.NotZero(t, userID)
}

func TestAuthRejectsInvalidToken(t *testing.T) {
	client := newTestClient(t)

	ctx := metadata.AppendToOutgoingContext(context.Background(), AuthMetadataKey, "not-a-token")
	_, err := client.ListUserURLs(ctx, &emptypb.Empty{})
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}
