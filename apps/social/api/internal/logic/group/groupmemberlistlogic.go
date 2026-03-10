package group

import (
	"context"
	"my_IMSystem/apps/social/rpc/social"
	"my_IMSystem/apps/user/rpc/user"

	"my_IMSystem/apps/social/api/internal/svc"
	"my_IMSystem/apps/social/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GroupMemberListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 群成员列表列表
func NewGroupMemberListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupMemberListLogic {
	return &GroupMemberListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GroupMemberListLogic) GroupMemberList(req *types.GroupMemberListReq) (resp *types.GroupMemberListResp, err error) {
	groupMembers, err := l.svcCtx.Social.GroupMemberList(l.ctx, &social.GroupMemberListRequest{
		GroupId: req.GroupId,
	})
	if err != nil {
		return nil, err
	}

	// 如果没有成员
	if len(groupMembers.List) == 0 {
		return &types.GroupMemberListResp{}, nil
	}

	// 根据成员id获取成员信息
	uids := make([]string, 0, len(groupMembers.List))
	for _, member := range groupMembers.List {
		uids = append(uids, member.UserId)
	}

	// 根据uids获取用户信息
	users, err := l.svcCtx.User.FindUser(l.ctx, &user.FindUserRequest{
		Ids: uids,
	})
	if err != nil {
		return &types.GroupMemberListResp{}, nil
	}

	// 拼装返回数据
	// 将成员信息存入map，方便查找
	userRecords := make(map[string]*user.UserEntity, len(users.Users))
	for i, _ := range users.Users {
		userRecords[users.Users[i].Id] = users.Users[i]
	}

	respList := make([]*types.GroupMembers, 0, len(groupMembers.List))
	for _, member := range groupMembers.List {
		// 构造基础信息
		memberInfo := &types.GroupMembers{
			UserId:    member.UserId,
			RoleLevel: int(member.RoleType),
		}
		// 补充用户信息
		if userInfo, ok := userRecords[member.UserId]; ok {
			memberInfo.Nickname = userInfo.Nickname
			memberInfo.UserAvatarUrl = userInfo.Avatar
		}
		respList = append(respList, memberInfo)
	}

	resp = &types.GroupMemberListResp{
		List: respList,
	}
	return
}
