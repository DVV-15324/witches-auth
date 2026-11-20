package dpop

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const DPoPNonceHeader = "DPoP-Nonce"

// DPoPMiddleware verify DPoP proof theo RFC 9449.
// nonceTTL: thời gian sống của nonce server cấp.
// secret: khoá HMAC để ký nonce stateless.
func DPoPMiddleware(secret []byte, nonceTTL time.Duration, cache ReplayCache) gin.HandlerFunc {
	return func(c *gin.Context) {
		proof := c.GetHeader("DPoP")
		accessToken := extractDPoP(c)
		jkt, err := ExtractJKTFromToken(accessToken)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid_token"})
			return
		}

		htu := *c.Request.URL
		htu.RawQuery, htu.Fragment = "", ""
		if htu.Scheme == "" {
			if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
				htu.Scheme = proto
			} else {
				htu.Scheme = "https"
			}
		}
		if htu.Host == "" {
			htu.Host = c.Request.Host
		}

		_, err = VerifyProof(c.Request.Context(), VerifyOptions{
			Proof:       proof,
			AccessToken: accessToken,
			Method:      c.Request.Method,
			URI:         htu.String(),
			ExpectedJKT: jkt,
			ClockSkew:   5 * time.Second,
			ReplayCache: cache,
			NonceValidator: func(n string) error {
				return VerifySignedNonce(secret, n, nonceTTL)
			},
		})
		if err != nil {
			// RFC 9449 §8: nonce thiếu/sai/hết hạn → 401 + DPoP-Nonce mới
			if errors.Is(err, ErrNonceRequired) ||
				errors.Is(err, ErrInvalidNonce) ||
				errors.Is(err, ErrNonceExpired) {
				c.Header(DPoPNonceHeader, GenerateSignedNonce(secret))
				c.AbortWithStatusJSON(401, gin.H{
					"error":             "use_dpop_nonce",
					"error_description": "authorization server requires nonce in DPoP proof",
				})
				return
			}
			c.AbortWithStatusJSON(401, gin.H{
				"error":             "invalid_dpop_proof",
				"error_description": err.Error(),
			})
			return
		}
		c.Next()
	}
}

func extractDPoP(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	for _, prefix := range []string{"DPoP ", "Bearer "} {
		if len(auth) > len(prefix) && strings.EqualFold(auth[:len(prefix)], prefix) {
			return auth[len(prefix):]
		}
	}
	return ""
}

// ExtractJKTFromToken -> cnf.jkt
func ExtractJKTFromToken(tokenStr string) (string, error) {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return "", ErrInvalidJWT
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		// thử base64 có padding
		payload, err = base64.URLEncoding.DecodeString(parts[1])
		if err != nil {
			return "", err
		}
	}
	var claims map[string]interface{}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", err
	}
	cnf, ok := claims["cnf"].(map[string]interface{})
	if !ok {
		return "", ErrMissingCNF
	}
	jkt, ok := cnf["jkt"].(string)
	if !ok {
		return "", ErrMissingJKTInCNF
	}
	return jkt, nil
}
