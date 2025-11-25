package id

import (
	"crypto/rand"
	"fmt"
)

// GenerateCardID returns a 5-character non ambiguous uppercase alphanumeric ID.
// Excludes: I, L, O, 0, 1 to reduce confusion.
// Charset: A B C D E F G H J K M N P Q R S T U V W X Y Z 2 3 4 5 6 7 8 9
var charset = []byte("ABCDEFGHJKMNPQRSTUVWXYZ23456789")

func GenerateCardID() (string, error) {
	b := make([]byte, 5)
	// read cryptographically secure random bytes & map into charset
	raw := make([]byte, 5)
	_, err := rand.Read(raw)
	if err != nil {
		return "", fmt.Errorf("id: rand read: %w", err)
	}
	for i := 0; i < 5; i++ {
		b[i] = charset[int(raw[i])%len(charset)]
	}
	return string(b), nil
}
