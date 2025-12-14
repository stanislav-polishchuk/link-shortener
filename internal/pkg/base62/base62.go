package base62

import (
	"strings"
)

const (
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	base     = int64(len(alphabet))
)

func Encode(id int64) string {
	if id == 0 {
		return "0"
	}

	var sb strings.Builder
	for id > 0 {
		rem := id % base
		sb.WriteByte(alphabet[rem])
		id = id / base
	}

	// Reverse
	chars := []byte(sb.String())
	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		chars[i], chars[j] = chars[j], chars[i]
	}

	return string(chars)
}
