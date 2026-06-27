package shorter

import "testing"

func BenchmarkShorten(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Shorten("https://practicum.yandex.ru/learn/go-advanced")
	}
}
