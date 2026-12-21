// Package ids generates random identifiers without third party dependencies.
package ids

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
)

// New returns a short random hex id (16 chars).
func New() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// UUID returns a random RFC 4122 version 4 UUID.
func UUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Intn returns a random int in [0, n). It returns 0 when n <= 0.
func Intn(n int) int {
	if n <= 0 {
		return 0
	}
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0
	}
	return int(v.Int64())
}

const alnum = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// String returns a random alphanumeric string of length n.
func String(n int) string {
	out := make([]byte, n)
	for i := range out {
		out[i] = alnum[Intn(len(alnum))]
	}
	return string(out)
}
