package logic

import (
	"context"
	"database/sql"
	"my_IMSystem/apps/user/models"
	"my_IMSystem/pkg/ctxdata"
	"my_IMSystem/pkg/encrypt"
	"my_IMSystem/pkg/wuid"
	"my_IMSystem/pkg/xerr"
	"time"

	"my_IMSystem/apps/user/rpc/internal/svc"
	"my_IMSystem/apps/user/rpc/user"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

var (
	ErrPhoneIsRegistered = xerr.New(xerr.SERVER_COMMON_ERROR, "手机号已注册过")
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *user.RegisterRequest) (*user.RegisterResponse, error) {
	// 验证是否存在用户（手机号码）
	userEntity, err := l.svcCtx.UserModels.FindByPhone(l.ctx, in.Phone)
	if err != nil && err != models.ErrNotFound {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找用户电话号%v出错，错误信息：%v", in.Phone, err)
	}
	if userEntity != nil {
		return nil, errors.WithStack(ErrPhoneIsRegistered)
	}
	// 定义用户数据
	userEntity = &models.Users{
		Id:       wuid.GenID(),
		Avatar:   in.Avatar,
		Nickname: in.Nickname,
		Phone:    in.Phone,
	}
	if len(in.Password) > 0 {
		genPassword, err := encrypt.GenPasswordHash([]byte(in.Password))
		if err != nil {
			return nil, errors.Wrapf(xerr.NewInternalErr(), "加密用户密码失败，错误信息：%v", err)
		}
		userEntity.Password = sql.NullString{
			String: string(genPassword),
			Valid:  true,
		}
	}
	// 新增用户
	_, err = l.svcCtx.UserModels.Insert(l.ctx, userEntity)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "新增用户失败，用户信息：%+v，错误信息：%v", userEntity, err)
	}
	// 生成token
	now := time.Now().Unix()
	token, err := ctxdata.GenJwtToken(l.svcCtx.Config.Jwt.AccessSecret, now, l.svcCtx.Config.Jwt.AccessExpire, userEntity.Id)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "生成token失败，用户ID：%v，错误信息：%v", userEntity.Id, err)
	}
	return &user.RegisterResponse{
		Token:  token,
		Expire: now + l.svcCtx.Config.Jwt.AccessExpire,
	}, nil
}
