package group

import (
	"context"
	"my_IMSystem/apps/social/rpc/socialclient"
	"my_IMSystem/pkg/constants"

	"my_IMSystem/apps/social/api/internal/svc"
	"my_IMSystem/apps/social/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GroupMemberOnlineLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 群成员在线列表
func NewGroupMemberOnlineLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupMemberOnlineLogic {
	return &GroupMemberOnlineLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GroupMemberOnlineLogic) GroupMemberOnline(req *types.GroupMemberOnlineReq) (resp *types.GroupMemberOnlineResp, err error) {
	groupMembers, err := l.svcCtx.Social.GroupMemberList(l.ctx, &socialclient.GroupMemberListRequest{
		GroupId: req.GroupId,
	})
	if err != nil || len(groupMembers.List) == 0 {
		return &types.GroupMemberOnlineResp{}, err
	}

	// 查询，缓存中查询在线的用户
	uids := make([]string, 0, len(groupMembers.List))
	for _, member := range groupMembers.List {
		uids = append(uids, member.UserId)
	}

	onlines, err := l.svcCtx.Redis.Hgetall(constants.REDIS_ONLINE_USER)
	if err != nil {
		return nil, err
	}

	resOnlineList := make(map[string]bool, len(uids))
	for _, s := range uids {
		if _, ok := onlines[s]; ok {
			resOnlineList[s] = true
		} else {
			resOnlineList[s] = false
		}
	}

	resp = &types.GroupMemberOnlineResp{
		OnlineList: resOnlineList,
	}

	return
}
