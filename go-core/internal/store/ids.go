package store

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

func Now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func NewID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}

type scanner interface {
	Scan(dest ...any) error
}
