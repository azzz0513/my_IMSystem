package user

import (
	"context"
	"my_IMSystem/apps/user/rpc/user"
	"my_IMSystem/pkg/ctxdata"

	"my_IMSystem/apps/user/api/internal/svc"
	"my_IMSystem/apps/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取用户信息
func NewDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DetailLogic {
	return &DetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DetailLogic) Detail(req *types.GetUserInfoRequest) (resp *types.GetUserInfoResponse, err error) {
	// 从token中获取用户ID
	uid := ctxdata.GetUid(l.ctx)

	userInfoResp, err := l.svcCtx.User.GetUserInfo(l.ctx, &user.GetUserInfoRequest{
		UserId: uid,
	})
	if err != nil {
		return nil, err
	}

	resp = &types.GetUserInfoResponse{
		Info: types.User{
			Id:       userInfoResp.User.Id,
			Nickname: userInfoResp.User.Nickname,
			Avatar:   userInfoResp.User.Avatar,
			Mobile:   userInfoResp.User.Phone,
		},
	}

	return
}
