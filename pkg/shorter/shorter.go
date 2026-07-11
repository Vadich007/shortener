// Package shorter реализует утилиту сокращения URL на основе MD5-хэша.
package shorter

import (
	"crypto/md5"
	"encoding/hex"
)

// Shorten возвращает 32-символьный шестнадцатеричный MD5-хэш от originalLink,
// используемый в качестве короткого идентификатора ссылки.
func Shorten(originalLink string) string {
	hash := md5.Sum([]byte(originalLink))
	var encoded [32]byte
	hex.Encode(encoded[:], hash[:])
	return string(encoded[:])
}
