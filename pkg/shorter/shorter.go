package shorter

import (
	"crypto/md5"
	"encoding/hex"
)

func Shorten(originalLink string) string {
	hash := md5.Sum([]byte(originalLink))
	var encoded [32]byte
	hex.Encode(encoded[:], hash[:])
	return string(encoded[:])
}
