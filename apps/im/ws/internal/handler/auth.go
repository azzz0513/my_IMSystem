package handler

import (
	"context"
	"my_IMSystem/apps/im/ws/internal/svc"
	"my_IMSystem/pkg/ctxdata"
	"net/http"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/token"
)

type JwtAuth struct {
	svc         *svc.ServiceContext // 服务上下文
	parser      *token.TokenParser  // JWT令牌解析器
	logx.Logger                     // 日志记录器
}

func NewJwtAuth(svcCtx *svc.ServiceContext) *JwtAuth {
	return &JwtAuth{
		svc:    svcCtx,
		parser: token.NewTokenParser(),
		Logger: logx.WithContext(context.Background()),
	}
}

func (j *JwtAuth) Auth(w http.ResponseWriter, req *http.Request) bool {

	if token := req.Header.Get("sec-websocket-protocol"); token != "" {
		req.Header.Set("Authorization", token)
	}

	// 解析JWTtoken
	tok, err := j.parser.ParseToken(req, j.svc.Config.JwtAuth.AccessSecret, "")
	if err != nil {
		j.Errorf("parse token error: %v", err)
		return false
	}

	// 验证token有效性
	if !tok.Valid {
		j.Error("invalid token")
		return false
	}

	// 提取claims信息
	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		j.Error("invalid token claims")
		return false
	}
	if claims[ctxdata.Identity] == nil {
		j.Error("missing identity in token claims")
		return false
	}

	// 将用户身份信息存储到请求的上下文中
	*req = *req.WithContext(context.WithValue(req.Context(), ctxdata.Identity, claims[ctxdata.Identity]))

	return true
}

func (j *JwtAuth) UserId(r *http.Request) string {
	return ctxdata.GetUid(r.Context())
}
