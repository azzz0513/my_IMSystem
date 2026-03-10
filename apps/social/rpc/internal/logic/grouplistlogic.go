package logic

import (
	"context"
	"my_IMSystem/apps/social/rpc/internal/svc"
	"my_IMSystem/apps/social/rpc/social"
	"my_IMSystem/pkg/xerr"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type GroupListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGroupListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupListLogic {
	return &GroupListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GroupList 获取群组列表
func (l *GroupListLogic) GroupList(in *social.GroupListRequest) (*social.GroupListResponse, error) {
	// 根据用户ID，获取用户所在的群组ID列表
	groupIds, err := l.svcCtx.GroupMembersModel.ListByUid(l.ctx, in.UserId)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找用户%v的群组列表出错，错误信息：%v", in.UserId, err)
	}

	if len(groupIds) == 0 {
		return &social.GroupListResponse{List: []*social.Group{}}, nil
	}

	// 根据群组ID列表，获取群组信息
	groupsList, err := l.svcCtx.GroupsModel.ListByGids(l.ctx, groupIds)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找群组信息出错，错误信息：%v", err)
	}

	// 拼装返回结果
	var groups []*social.Group
	for _, g := range groupsList {
		groups = append(groups, &social.Group{
			Id:        g.Id,
			Name:      g.Name,
			Icon:      g.Icon,
			GroupType: int32(g.GroupType),
			Status:    int32(g.Status.Int64),
		})
	}

	return &social.GroupListResponse{
		List: groups,
	}, nil
}
