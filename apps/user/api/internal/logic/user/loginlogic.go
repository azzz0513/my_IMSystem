package user

import (
	"context"
	"my_IMSystem/apps/user/rpc/user"
	"my_IMSystem/pkg/constants"

	"my_IMSystem/apps/user/api/internal/svc"
	"my_IMSystem/apps/user/api/internal/types"

	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户登录
func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginRequest) (resp *types.LoginResponse, err error) {
	loginResp, err := l.svcCtx.User.Login(l.ctx, &user.LoginRequest{
		Phone:    req.Phone,
		Password: req.Password,
	})
	if err != nil {
		return nil, err
	}

	resp = new(types.LoginResponse)
	if err := copier.Copy(resp, loginResp); err != nil {
		return nil, err
	}

	// 处理登入后的业务
	err = l.svcCtx.Redis.HsetCtx(l.ctx, constants.REDIS_ONLINE_USER, loginResp.Id, "1")
	if err != nil {
		return nil, err
	}
	return
}
