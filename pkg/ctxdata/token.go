package ctxdata

import "github.com/golang-jwt/jwt"

const Identity = "my_im_system"

// GenJwtToken 生成 JWT Token
func GenJwtToken(secretKey string, iat, seconds int64, uid string) (string, error) {
	claims := make(jwt.MapClaims)
	claims["exp"] = iat + seconds // 过期时间
	claims["iat"] = iat           // 签发时间
	claims[Identity] = uid        // 用户 ID

	// 创建 token
	token := jwt.New(jwt.SigningMethodHS256)
	token.Claims = claims

	return token.SignedString([]byte(secretKey))
}
