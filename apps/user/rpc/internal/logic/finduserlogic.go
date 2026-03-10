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

type FindUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFindUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindUserLogic {
	return &FindUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// FindUser 根据手机号、用户名或用户ID列表查询用户信息
func (l *FindUserLogic) FindUser(in *user.FindUserRequest) (*user.FindUserResponse, error) {
	// 根据手机号、用户名或用户ID列表查询用户信息
	var (
		userEntitys []*models.Users
		err         error
	)

	if in.Phone != "" {
		// 根据手机号查询单个用户
		userEntity, err := l.svcCtx.UserModels.FindByPhone(l.ctx, in.Phone)
		if err != nil {
			return nil, errors.WithStack(ErrUserNotFound)
		}
		userEntitys = append(userEntitys, userEntity)
	} else if in.Name != "" {
		// 根据用户名查询用户列表
		userEntitys, err = l.svcCtx.UserModels.ListByName(l.ctx, in.Name)
	} else if len(in.Ids) > 0 {
		// 根据用户ID列表查询用户列表
		userEntitys, err = l.svcCtx.UserModels.ListByIds(l.ctx, in.Ids)
	}

	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查询用户信息出错，错误信息：%v", err)
	}

	var resp []*user.UserEntity
	for _, userEntity := range userEntitys {
		resp = append(resp, &user.UserEntity{
			Id:       userEntity.Id,
			Nickname: userEntity.Nickname,
			Avatar:   userEntity.Avatar,
			Phone:    userEntity.Phone,
		})
	}

	return &user.FindUserResponse{
		Users: resp,
	}, nil
}
