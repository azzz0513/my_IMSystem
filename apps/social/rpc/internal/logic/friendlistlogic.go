package logic

import (
	"context"
	"my_IMSystem/pkg/xerr"

	"my_IMSystem/apps/social/rpc/internal/svc"
	"my_IMSystem/apps/social/rpc/social"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type FriendListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFriendListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FriendListLogic {
	return &FriendListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// FriendList 获取好友列表
func (l *FriendListLogic) FriendList(in *social.FriendListRequest) (*social.FriendListResponse, error) {
	// 查询指定用户的好友
	friendsList, err := l.svcCtx.FriendsModel.ListByUid(l.ctx, in.UserId)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找用户%v的好友列表出错，错误信息：%v", in.UserId, err)
	}

	// 拼装返回数据
	var respList []*social.Friends
	for _, v := range friendsList {
		respList = append(respList, &social.Friends{
			UserId:    v.UserId,
			Remark:    v.Remark.String,
			FriendUid: v.FriendUid,
			AddSource: int32(v.AddSource.Int64),
		})
	}
	return &social.FriendListResponse{
		List: respList,
	}, nil
}
