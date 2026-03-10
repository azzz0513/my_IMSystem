package friend

import (
	"context"
	"my_IMSystem/apps/social/rpc/social"
	"my_IMSystem/apps/user/rpc/user"
	"my_IMSystem/apps/user/rpc/userclient"
	"my_IMSystem/pkg/ctxdata"

	"my_IMSystem/apps/social/api/internal/svc"
	"my_IMSystem/apps/social/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FriendListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 好友列表
func NewFriendListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FriendListLogic {
	return &FriendListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FriendListLogic) FriendList(req *types.FriendListReq) (resp *types.FriendListResp, err error) {
	// 获取用户ID
	uid := ctxdata.GetUid(l.ctx)
	// 调用RPC获取好友列表
	friends, err := l.svcCtx.Social.FriendList(l.ctx, &social.FriendListRequest{
		UserId: uid,
	})
	if err != nil {
		return nil, err
	}

	// 如果好友列表为空，直接返回
	if len(friends.List) == 0 {
		return &types.FriendListResp{}, nil
	}

	// 根据好友id获取好友信息
	uids := make([]string, 0, len(friends.List))
	for _, friend := range friends.List {
		uids = append(uids, friend.FriendUid)
	}

	// 根据uids获取用户信息
	users, err := l.svcCtx.User.FindUser(l.ctx, &user.FindUserRequest{
		Ids: uids,
	})
	if err != nil {
		return &types.FriendListResp{}, nil
	}

	// 构造返回结果
	// 将好友信息存入map，方便查找
	userRecords := make(map[string]*userclient.UserEntity, len(users.Users))
	for i, _ := range users.Users {
		userRecords[users.Users[i].Id] = users.Users[i]
	}

	respList := make([]*types.Friends, 0, len(friends.List))
	for _, v := range friends.List {
		// 构造好友信息
		friendInfo := &types.Friends{
			Id:        v.Id, // 好友关系ID
			FriendUid: v.FriendUid,
			Remark:    v.Remark,
		}
		if u, ok := userRecords[v.FriendUid]; ok {
			friendInfo.Nickname = u.Nickname
			friendInfo.Avatar = u.Avatar
		}
		respList = append(respList, friendInfo)
	}

	resp = &types.FriendListResp{
		List: respList,
	}
	return
}
