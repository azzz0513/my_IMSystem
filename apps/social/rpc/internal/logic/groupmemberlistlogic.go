package logic

import (
	"context"
	"my_IMSystem/pkg/xerr"

	"my_IMSystem/apps/social/rpc/internal/svc"
	"my_IMSystem/apps/social/rpc/social"

	"github.com/jinzhu/copier"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type GroupMemberListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGroupMemberListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupMemberListLogic {
	return &GroupMemberListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GroupMemberList 获取群成员列表
func (l *GroupMemberListLogic) GroupMemberList(in *social.GroupMemberListRequest) (*social.GroupMemberListResponse, error) {
	members, err := l.svcCtx.GroupMembersModel.ListByGid(l.ctx, in.GroupId)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找群%v成员列表出错，错误信息：%v", in.GroupId, err)
	}

	if len(members) == 0 {
		return &social.GroupMemberListResponse{List: []*social.GroupMember{}}, nil
	}

	// 拼装返回结果
	groupMembers := make([]*social.GroupMember, 0, len(members))
	copier.Copy(&groupMembers, members)

	return &social.GroupMemberListResponse{
		List: groupMembers,
	}, nil
}
