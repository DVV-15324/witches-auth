package dpop

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func VerifyProof(ctx context.Context, opts VerifyOptions) (*VerifyProofResult, error) {
	if opts.ClockSkew == 0 {
		opts.ClockSkew = 5 * time.Second
	}
	if opts.MaxAge == 0 {
		opts.MaxAge = ProofMaxAge
	}
	if err := validateVerifyOptions(opts); err != nil {
		return nil, err
	}
	claims, jwk, err := parseAndVerifyProof(opts.Proof, opts.ClockSkew)
	if err != nil {
		return nil, err
	}
	if err := validateClaims(claims, opts.Method, opts.URI, opts.ClockSkew, opts.MaxAge); err != nil {
		return nil, err
	}
	if err := validateATH(claims, opts.AccessToken); err != nil {
		return nil, err
	}
	if err := validateJKT(jwk, opts.ExpectedJKT); err != nil {
		return nil, err
	}
	if err := validateNonce(claims, opts.NonceValidator); err != nil {
		return nil, err
	}
	if err := validateJTIReplay(ctx, claims, opts.ReplayCache, opts.ClockSkew, opts.MaxAge); err != nil {
		return nil, err
	}
	return &VerifyProofResult{Claims: claims, JKT: opts.ExpectedJKT}, nil
}

func validateVerifyOptions(opts VerifyOptions) error {
	if opts.Proof == "" {
		return ErrInvalidProof
	}
	if opts.Method == "" || opts.URI == "" {
		return fmt.Errorf("method and URI are required")
	}
	if opts.ExpectedJKT == "" {
		return fmt.Errorf("expected JKT is required")
	}
	return nil
}

func validateNonce(claims *DPoPClaims, validator func(string) error) error {
	if validator == nil {
		return nil
	}
	if claims.Nonce == "" {
		return ErrNonceRequired
	}
	return validator(claims.Nonce)
}

func validateJTIReplay(ctx context.Context, claims *DPoPClaims, cache ReplayCache, skew, maxAge time.Duration) error {
	if cache == nil {
		return nil
	}
	if claims.ID == "" {
		return ErrInvalidProof
	}
	ttl := maxAge + 2*skew + time.Minute
	seen, err := cache.Seen(ctx, claims.ID, ttl)
	if err != nil {
		return fmt.Errorf("replay cache: %w", err)
	}
	if seen {
		return ErrReplayDetected
	}
	return nil
}

func parseAndVerifyProof(tokenStr string, clockSkew time.Duration) (*DPoPClaims, *JWK, error) {
	var claims DPoPClaims
	token, err := jwt.ParseWithClaims(tokenStr, &claims, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodES256 {
			return nil, ErrInvalidProofAlg
		}
		typ, ok := t.Header["typ"].(string)
		if !ok || !strings.EqualFold(typ, "dpop+jwt") {
			return nil, ErrInvalidProofType
		}
		rawJWK, ok := t.Header["jwk"]
		if !ok {
			return nil, ErrMissingJWK
		}
		jwk, err := jwkFromRaw(rawJWK)
		if err != nil {
			return nil, err
		}
		pub, err := JWKToPublicKey(jwk)
		if err != nil {
			return nil, fmt.Errorf("invalid public key: %w", err)
		}
		return pub, nil
	}, jwt.WithLeeway(clockSkew))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidProof, err)
	}
	rawJWK, ok := token.Header["jwk"]
	if !ok {
		return nil, nil, ErrMissingJWK
	}
	jwk, err := jwkFromRaw(rawJWK)
	if err != nil {
		return nil, nil, err
	}
	return &claims, jwk, nil
}

func jwkFromRaw(raw interface{}) (*JWK, error) {
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, ErrInvalidProof
	}
	var jwk JWK
	if err := json.Unmarshal(b, &jwk); err != nil {
		return nil, ErrInvalidProof
	}
	return &jwk, nil
}

func validateClaims(claims *DPoPClaims, method, uri string, clockSkew, maxAge time.Duration) error {
	if !strings.EqualFold(claims.HTM, method) {
		return ErrInvalidHTM
	}
	if claims.HTU != uri {
		return ErrInvalidHTU
	}
	if claims.IssuedAt == nil {
		return ErrInvalidProof
	}
	now := time.Now()
	if claims.IssuedAt.Time.After(now.Add(clockSkew)) {
		return ErrProofNotYetValid
	}
	if claims.IssuedAt.Time.Before(now.Add(-clockSkew - maxAge)) {
		return ErrProofExpired
	}
	if claims.ID == "" {
		return ErrInvalidProof
	}
	return nil
}
func validateATH(claims *DPoPClaims, accessToken string) error {
	if accessToken == "" {
		// Nếu không có access token thì không yêu cầu ATH
		return nil
	}
	hash := sha256.Sum256([]byte(accessToken))
	expected := base64.RawURLEncoding.EncodeToString(hash[:])
	if claims.ATH != expected {
		return ErrInvalidATH
	}
	return nil
}

func validateJKT(jwk *JWK, expectedJKT string) error {
	actual, err := JWKThumbprint(jwk)
	if err != nil {
		return fmt.Errorf("calculate JKT: %w", err)
	}
	if actual != expectedJKT {
		return ErrJKTMismatch
	}
	return nil
}
