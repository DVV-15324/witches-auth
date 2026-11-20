package dpop

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

type DPoPClaims struct {
	HTU   string `json:"htu"`
	HTM   string `json:"htm"`
	ATH   string `json:"ath,omitempty"`
	Nonce string `json:"nonce,omitempty"`
	jwt.RegisteredClaims
}

type DPoPHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
	JWK *JWK   `json:"jwk,omitempty"`
}

type ProofOptions struct {
	Method      string
	URI         string
	AccessToken string
	JTI         string
	Nonce       string
	IssuedAt    *time.Time
}

type VerifyOptions struct {
	Proof          string
	AccessToken    string
	Method         string
	URI            string
	ExpectedJKT    string
	ClockSkew      time.Duration
	MaxAge         time.Duration
	NonceValidator func(nonce string) error
	ReplayCache    ReplayCache
}

type VerifyProofResult struct {
	Claims *DPoPClaims
	JKT    string
}

type ReplayCache interface {
	Seen(ctx context.Context, jti string, ttl time.Duration) (bool, error)
}
