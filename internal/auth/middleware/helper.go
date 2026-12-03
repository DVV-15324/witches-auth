package middleware

import (
	"errors"
	"github.com/gin-gonic/gin"
	"strings"
)

type ExtraRQCxt struct {
	Sid string
}

func ExtractToken(c *gin.Context) (string, string, error) {
	atDPoP := c.GetHeader("Authorization")
	if atDPoP == "" {
		ck, err := c.Cookie("access_token")
		if err != nil || ck == "" {
			return "", "", errors.New("no credentials")
		}
		return ck, "", nil
	}
	parts := strings.Fields(atDPoP)
	if len(parts) != 2 {
		return "", "", errors.New("invalid authorization header format")
	}
	switch parts[0] {
	case "DPoP":
		dpopProof := c.GetHeader("DPoP")
		if dpopProof == "" {
			return "", "", errors.New("DPoP proof required")
		}
		return parts[1], dpopProof, nil
	default:
		return "", "", errors.New("unsupported authorization scheme")
	}
}
