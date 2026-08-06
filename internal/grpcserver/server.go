package grpcserver

import (
	"context"
	"errors"

	"github.com/Vadich007/shortener/internal/audit"
	"github.com/Vadich007/shortener/internal/model"
	"github.com/Vadich007/shortener/internal/pb"
	"github.com/Vadich007/shortener/internal/service"
	"github.com/Vadich007/shortener/internal/usecase"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// ExistingShortURLMetadataKey — ключ trailer-метаданных.
const ExistingShortURLMetadataKey = "existing-short-url"

// ShortenerServer реализует gRPC-сервис ShortenerService.
type ShortenerServer struct {
	pb.UnimplementedShortenerServiceServer
	useCase *usecase.LinkUseCase
}

// NewShortenerServer создаёт ShortenerServer с заданным сервисом и необязательным аудит-нотификатором.
func NewShortenerServer(service service.Service, notifier *audit.Notifier) *ShortenerServer {
	return &ShortenerServer{useCase: usecase.NewLinkUseCase(service, notifier)}
}

// ShortenURL сокращает переданный URL и возвращает короткую ссылку.
func (s *ShortenerServer) ShortenURL(ctx context.Context, req *pb.URLShortenRequest) (*pb.URLShortenResponse, error) {
	if req.GetUrl() == "" {
		return nil, status.Error(codes.InvalidArgument, "url is required")
	}

	userID, _ := GetUserIDFromContext(ctx)
	shortedLink, err := s.useCase.ShortenURL(req.GetUrl(), userID)
	if err != nil {
		var linkAlreadyExistError *model.LinkAlreadyExistError
		if errors.As(err, &linkAlreadyExistError) {
			if err := grpc.SetTrailer(ctx, metadata.Pairs(ExistingShortURLMetadataKey, shortedLink)); err != nil {
				return nil, status.Error(codes.Internal, "failed to send existing short url")
			}
			return nil, status.Error(codes.AlreadyExists, "url is already shortened")
		}
		return nil, status.Error(codes.Internal, "failed to shorten url")
	}

	return &pb.URLShortenResponse{Result: shortedLink}, nil
}

// ExpandURL возвращает оригинальный URL по короткому идентификатору.
func (s *ShortenerServer) ExpandURL(ctx context.Context, req *pb.URLExpandRequest) (*pb.URLExpandResponse, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	userID, _ := GetUserIDFromContext(ctx)
	originalLink, err := s.useCase.ExpandURL(req.GetId(), userID)
	if err != nil {
		var deletedErr *model.LinkDeletedError
		if errors.As(err, &deletedErr) {
			return nil, status.Error(codes.NotFound, "link is deleted")
		}
		return nil, status.Error(codes.NotFound, "link not found")
	}

	return &pb.URLExpandResponse{Result: originalLink}, nil
}

// ListUserURLs возвращает все не удалённые короткие ссылки текущего пользователя.
func (s *ShortenerServer) ListUserURLs(ctx context.Context, _ *emptypb.Empty) (*pb.UserURLsResponse, error) {
	userID, _ := GetUserIDFromContext(ctx)
	urls, err := s.useCase.ListUserURLs(userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get user urls")
	}

	resp := &pb.UserURLsResponse{Url: make([]*pb.URLData, 0, len(urls))}
	for _, u := range urls {
		resp.Url = append(resp.Url, &pb.URLData{
			ShortUrl:    u.ShortURL,
			OriginalUrl: u.OriginalURL,
		})
	}

	return resp, nil
}
