package user

import (
	"context"
	"my_IMSystem/apps/user/rpc/user"

	"my_IMSystem/apps/user/api/internal/svc"
	"my_IMSystem/apps/user/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户注册
func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterRequest) (resp *types.RegisterResponse, err error) {
	registerResp, err := l.svcCtx.User.Register(l.ctx, &user.RegisterRequest{
		Phone:    req.Phone,
		Password: req.Password,
		Nickname: req.Nickname,
		Avatar:   req.Avatar,
	})
	if err != nil {
		return nil, err
	}

	resp = &types.RegisterResponse{
		Token:  registerResp.Token,
		Expire: registerResp.Expire,
	}

	return
}
