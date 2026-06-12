package courier

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// go-zero 的 jwt 解析期望 map[string]any 格式，
// 所以用 MapClaims 签发，中间件用 ctx.Value("courierId") 就能拿到。
func GenJwtToken(secret string, courierId, role, outletId int64, name string, expireSec int64) (string, int64, error) {
	now := time.Now()
	expireAt := now.Unix() + expireSec

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"courierId": courierId,
		"role":      role,
		"outletId":  outletId,
		"name":      name,
		"iat":       now.Unix(),
		"exp":       expireAt,
	})
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", 0, err
	}
	return signed, expireAt, nil
}
