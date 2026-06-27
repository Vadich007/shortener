package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/Vadich007/shortener/internal/config"
	"github.com/Vadich007/shortener/internal/model"
	"github.com/Vadich007/shortener/internal/repository/memory"
	"github.com/Vadich007/shortener/pkg/shorter"
)

func newBenchService(b *testing.B) *LinkService {
	b.Helper()
	repo, _ := memory.NewMemoryLinkRepository()
	conf := config.Config{
		ServerAddress: "localhost:8080",
		BaseURL:       "http://localhost:8080",
	}
	return NewLinkService(context.Background(), repo, conf)
}

func BenchmarkAddLink(b *testing.B) {
	s := newBenchService(b)
	b.ReportAllocs()
	for b.Loop() {
		s.AddLink("https://practicum.yandex.ru/learn/go-advanced", 1)
	}
}

func BenchmarkGetLink(b *testing.B) {
	s := newBenchService(b)
	const url = "https://practicum.yandex.ru/learn/go-advanced"
	s.AddLink(url, 1)
	key := shorter.Shorten(url)
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		s.GetLink(key)
	}
}

func BenchmarkAddLinksBatch(b *testing.B) {
	s := newBenchService(b)
	batch := []model.BatchRecordRequest{
		{CorrelationID: "1", OriginalURL: "https://example1.com/path"},
		{CorrelationID: "2", OriginalURL: "https://example2.com/path"},
		{CorrelationID: "3", OriginalURL: "https://example3.com/path"},
		{CorrelationID: "4", OriginalURL: "https://example4.com/path"},
		{CorrelationID: "5", OriginalURL: "https://example5.com/path"},
	}
	b.ReportAllocs()
	for b.Loop() {
		s.AddLinksBatch(batch, 1)
	}
}

func BenchmarkGetUserUrls(b *testing.B) {
	s := newBenchService(b)
	for i := range 100 {
		s.AddLink(fmt.Sprintf("https://example%d.com/path/to/resource", i), 1)
	}
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		s.GetUserUrls(1)
	}
}
