package user

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"my_IMSystem/apps/user/api/internal/logic/user"
	"my_IMSystem/apps/user/api/internal/svc"
	"my_IMSystem/apps/user/api/internal/types"
)

// 获取用户信息
func DetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetUserInfoRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := user.NewDetailLogic(r.Context(), svcCtx)
		resp, err := l.Detail(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
