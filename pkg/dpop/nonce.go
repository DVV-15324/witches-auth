package dpop

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

// GenerateNonce tạo nonce ngẫu nhiên
func GenerateNonce() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// GenerateSignedNonce tạo nonce stateless: "<ts>.<hmac>".
// Dùng khi không muốn lưu state; server chỉ cần secret.
func GenerateSignedNonce(secret []byte) string {
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(ts))
	return base64.RawURLEncoding.EncodeToString([]byte(ts)) + "." +
		base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// VerifySignedNonce kiểm tra nonce sinh bởi GenerateSignedNonce và chưa quá ttl.
func VerifySignedNonce(secret []byte, nonce string, ttl time.Duration) error {
	parts := strings.Split(nonce, ".")
	if len(parts) != 2 {
		return ErrInvalidNonce
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return ErrInvalidNonce
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ErrInvalidNonce
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(payload)
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return ErrInvalidNonce
	}
	ts, err := strconv.ParseInt(string(payload), 10, 64)
	if err != nil {
		return ErrInvalidNonce
	}
	if time.Since(time.Unix(ts, 0)) > ttl {
		return ErrNonceExpired
	}
	return nil
}
