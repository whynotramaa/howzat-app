package secret

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"math/big"
	"strings"
)

const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func Code(n int) string {
	raw := make([]byte, n)
	_, _ = rand.Read(raw)
	for i, b := range raw {
		raw[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(raw)
}

func Digits(n int) string {
	raw := make([]byte, n)
	for i := range raw {
		d, _ := rand.Int(rand.Reader, big.NewInt(10))
		raw[i] = '0' + byte(d.Int64())
	}
	return string(raw)
}

func Token() string {
	raw := make([]byte, 24)
	_, _ = rand.Read(raw)
	return base64.RawURLEncoding.EncodeToString(raw)
}

func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func Clean(code string) string {
	return strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(code))
}

const (
	quiet = "abcdefghjkmnpqrstuvwxyz23456789"
	short = 10
)

func Short() string {
	raw := make([]byte, short)
	for i := range raw {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(quiet))))
		raw[i] = quiet[n.Int64()]
	}
	return string(raw)
}

func IsShort(s string) bool { return len(s) == short && strings.Trim(s, quiet) == "" }
