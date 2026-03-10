package user

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"my_IMSystem/apps/user/api/internal/logic/user"
	"my_IMSystem/apps/user/api/internal/svc"
	"my_IMSystem/apps/user/api/internal/types"
)

// 用户登录
func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LoginRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := user.NewLoginLogic(r.Context(), svcCtx)
		resp, err := l.Login(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
