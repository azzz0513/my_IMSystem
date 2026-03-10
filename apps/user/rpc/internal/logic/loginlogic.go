package logic

import (
	"context"
	"my_IMSystem/apps/user/models"
	"my_IMSystem/pkg/ctxdata"
	"my_IMSystem/pkg/encrypt"
	"my_IMSystem/pkg/xerr"
	"time"

	"my_IMSystem/apps/user/rpc/internal/svc"
	"my_IMSystem/apps/user/rpc/user"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

var (
	ErrPhoneNotRegistered = xerr.New(xerr.SERVER_COMMON_ERROR, "手机号未注册")
	ErrInvalidPassword    = xerr.New(xerr.SERVER_COMMON_ERROR, "密码错误")
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginLogic) Login(in *user.LoginRequest) (*user.LoginResponse, error) {
	// 验证是否存在用户（手机号码）
	userEntity, err := l.svcCtx.UserModels.FindByPhone(l.ctx, in.Phone)
	if err != nil {
		if err == models.ErrNotFound {
			// 返回错误以及错误的堆栈信息
			return nil, errors.WithStack(ErrPhoneNotRegistered)
		}
		// 返回错误以及错误的堆栈信息
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找用户电话号%v出错，错误信息：%v", in.Phone, err)
	}
	// 验证密码
	if !encrypt.ValidatePasswordHash(in.Password, userEntity.Password.String) {
		return nil, errors.WithStack(ErrInvalidPassword)
	}
	// 生成token
	now := time.Now().Unix()
	token, err := ctxdata.GenJwtToken(l.svcCtx.Config.Jwt.AccessSecret, now, l.svcCtx.Config.Jwt.AccessExpire, userEntity.Id)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "生成token失败，用户ID：%v，错误信息：%v", userEntity.Id, err)
	}
	return &user.LoginResponse{
		Id:     userEntity.Id,
		Token:  token,
		Expire: now + l.svcCtx.Config.Jwt.AccessExpire,
	}, nil
}
