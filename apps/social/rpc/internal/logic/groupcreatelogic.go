package logic

import (
	"context"
	"database/sql"
	"my_IMSystem/apps/social/models"
	"my_IMSystem/apps/social/rpc/internal/svc"
	"my_IMSystem/apps/social/rpc/social"
	"my_IMSystem/pkg/constants"
	"my_IMSystem/pkg/wuid"
	"my_IMSystem/pkg/xerr"
	"time"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type GroupCreateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGroupCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupCreateLogic {
	return &GroupCreateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GroupCreate 创建群
func (l *GroupCreateLogic) GroupCreate(in *social.GroupCreateRequest) (*social.GroupCreateResponse, error) {
	groups := &models.Groups{
		Id:         wuid.GenID(),
		Name:       in.Name,
		Icon:       in.Icon,
		CreatorUid: in.CreatorUid,
		CreatedAt:  time.Now(),
	}

	_, err := l.svcCtx.GroupsModel.Insert(l.ctx, groups)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "创建群出错，错误信息：%v", err)
	}

	// 将创建者加入群成员表
	_, err = l.svcCtx.GroupMembersModel.Insert(l.ctx, &models.GroupMembers{
		GroupId:   groups.Id,
		UserId:    in.CreatorUid,
		RoleLevel: int64(constants.OwnerRoleLevel),
		JoinTime: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		JoinSource: sql.NullInt64{
			Int64: int64(constants.SystemAddJoinSource),
			Valid: true,
		},
		InviterUid: sql.NullString{
			String: in.CreatorUid,
			Valid:  true,
		},
		OperatorUid: sql.NullString{
			String: in.CreatorUid,
			Valid:  true,
		},
	})
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "将创建者加入群成员表出错，错误信息：%v", err)
	}

	return &social.GroupCreateResponse{
		GroupId: groups.Id,
	}, nil
}
