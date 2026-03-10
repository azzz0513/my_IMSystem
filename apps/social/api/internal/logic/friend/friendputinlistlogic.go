package friend

import (
	"context"
	"my_IMSystem/apps/social/rpc/social"
	"my_IMSystem/apps/user/rpc/user"
	"my_IMSystem/pkg/ctxdata"

	"my_IMSystem/apps/social/api/internal/svc"
	"my_IMSystem/apps/social/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FriendPutInListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 好友申请列表
func NewFriendPutInListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FriendPutInListLogic {
	return &FriendPutInListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FriendPutInListLogic) FriendPutInList(req *types.FriendPutInListReq) (resp *types.FriendPutInListResp, err error) {
	// 获取用户Id
	uid := ctxdata.GetUid(l.ctx)
	// 调用RPC获取好友申请列表
	friendRequests, err := l.svcCtx.Social.FriendPutInList(l.ctx, &social.FriendPutInListRequest{
		UserId: uid,
	})
	if err != nil {
		return nil, err
	}

	// 如果好友申请列表为空，直接返回
	if len(friendRequests.List) == 0 {
		return &types.FriendPutInListResp{}, nil
	}

	// 根据好友申请查找信息
	uids := make([]string, 0, len(friendRequests.List))
	for _, friendRequest := range friendRequests.List {
		uids = append(uids, friendRequest.UserId)
	}

	// 根据uids获取用户信息
	users, err := l.svcCtx.User.FindUser(l.ctx, &user.FindUserRequest{
		Ids: uids,
	})
	if err != nil {
		return &types.FriendPutInListResp{}, nil
	}

	// 拼装返回数据
	userRecords := make(map[string]*user.UserEntity, len(users.Users))
	for i, _ := range users.Users {
		userRecords[users.Users[i].Id] = users.Users[i]
	}

	var respList []*types.FriendRequests
	for _, v := range friendRequests.List {
		respItem := &types.FriendRequests{
			UserId:       v.UserId,
			ReqMsg:       v.ReqMsg,
			ReqTime:      v.ReqTime,
			HandleResult: int(v.HandleResult),
		}
		if userInfo, ok := userRecords[v.UserId]; ok {
			respItem.Nickname = userInfo.Nickname
			respItem.Avatar = userInfo.Avatar
		}
	}

	resp = &types.FriendPutInListResp{
		List: respList,
	}
	return
}
