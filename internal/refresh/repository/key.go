package repository

import "fmt"

func (r *RefreshTokenRepository) cacheKeySid(userID int64, sid string) string {
	return fmt.Sprintf("refresh:user:%d:sid:%s", userID, sid)
}
