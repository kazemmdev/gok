package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// ErrInvalidToken means the token is malformed, forged or expired.
var ErrInvalidToken = errors.New("invalid or expired token")

// Claims is the token's content.
type Claims struct {
	Subject   string `json:"sub"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

var b64 = base64.RawURLEncoding.Strict()

// Sign encodes claims as an HS256 JWT.
func Sign(claims Claims, secret string) (string, error) {
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	body := b64.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + b64.EncodeToString(payload)
	return body + "." + b64.EncodeToString(mac(body, secret)), nil
}

// Parse verifies an HS256 JWT and returns its claims. Any other algorithm
// ("none" included) is rejected, and so is a token without sub or exp.
func Parse(token, secret string, now time.Time) (Claims, error) {
	var claims Claims
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return claims, ErrInvalidToken
	}
	sig, err := b64.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, mac(parts[0]+"."+parts[1], secret)) {
		return claims, ErrInvalidToken
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if !decode(parts[0], &header) || header.Alg != "HS256" || !decode(parts[1], &claims) {
		return Claims{}, ErrInvalidToken
	}
	if claims.Subject == "" || now.Unix() >= claims.ExpiresAt {
		return Claims{}, ErrInvalidToken
	}
	return claims, nil
}

func mac(body, secret string) []byte {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(body))
	return h.Sum(nil)
}

func decode(part string, dst any) bool {
	data, err := b64.DecodeString(part)
	return err == nil && json.Unmarshal(data, dst) == nil
}
