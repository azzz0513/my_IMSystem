package group

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"my_IMSystem/apps/social/api/internal/logic/group"
	"my_IMSystem/apps/social/api/internal/svc"
	"my_IMSystem/apps/social/api/internal/types"
)

// 群成员列表列表
func GroupMemberListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GroupMemberListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := group.NewGroupMemberListLogic(r.Context(), svcCtx)
		resp, err := l.GroupMemberList(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
