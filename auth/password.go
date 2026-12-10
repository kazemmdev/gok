package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"strconv"
	"strings"
)

// The cost of a hash. It is stored in each hash, so it can be raised later
// without breaking existing passwords.
const (
	iterations = 600_000
	saltLen    = 16
	keyLen     = 32
	scheme     = "pbkdf2-sha256"
)

// HashPassword returns a salted PBKDF2-SHA256 hash:
// pbkdf2-sha256$iterations$salt$key.
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keyLen)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s$%d$%s$%s", scheme, iterations, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// CheckPassword reports whether password matches hash. A malformed or empty
// hash takes as long as a real one, so login can call it with "" for an
// unknown user and not reveal, by timing, which accounts exist.
func CheckPassword(hash, password string) bool {
	iter, salt, want, ok := parseHash(hash)
	if !ok {
		iter, salt, want = iterations, make([]byte, saltLen), make([]byte, keyLen)
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iter, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1 && ok
}

func parseHash(hash string) (iter int, salt, key []byte, ok bool) {
	p := strings.Split(hash, "$")
	if len(p) != 4 || p[0] != scheme {
		return 0, nil, nil, false
	}
	iter, err1 := strconv.Atoi(p[1])
	salt, err2 := b64.DecodeString(p[2])
	key, err3 := b64.DecodeString(p[3])
	ok = err1 == nil && err2 == nil && err3 == nil && iter > 0 && len(key) == keyLen
	return iter, salt, key, ok
}
