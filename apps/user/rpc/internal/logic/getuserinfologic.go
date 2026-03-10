package logic

import (
	"context"
	"my_IMSystem/apps/user/models"
	"my_IMSystem/pkg/xerr"

	"my_IMSystem/apps/user/rpc/internal/svc"
	"my_IMSystem/apps/user/rpc/user"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

var (
	ErrUserNotFound = xerr.New(xerr.SERVER_COMMON_ERROR, "用户不存在")
)

type GetUserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetUserInfo 获取用户信息
func (l *GetUserInfoLogic) GetUserInfo(in *user.GetUserInfoRequest) (*user.GetUserInfoResponse, error) {
	userEntity, err := l.svcCtx.UserModels.FindOne(l.ctx, in.UserId)
	if err != nil {
		if err == models.ErrNotFound {
			return nil, errors.WithStack(ErrUserNotFound)
		}
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找用户ID%v出错，错误信息：%v", in.UserId, err)
	}

	resp := &user.UserEntity{
		Id:       userEntity.Id,
		Nickname: userEntity.Nickname,
		Avatar:   userEntity.Avatar,
		Phone:    userEntity.Phone,
	}

	return &user.GetUserInfoResponse{
		User: resp,
	}, nil
}
