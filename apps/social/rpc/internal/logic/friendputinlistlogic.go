package logic

import (
	"context"
	"my_IMSystem/pkg/xerr"

	"my_IMSystem/apps/social/rpc/internal/svc"
	"my_IMSystem/apps/social/rpc/social"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type FriendPutInListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFriendPutInListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FriendPutInListLogic {
	return &FriendPutInListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// FriendPutInList 好友申请列表
func (l *FriendPutInListLogic) FriendPutInList(in *social.FriendPutInListRequest) (*social.FriendPutInListResponse, error) {
	// 根据用户ID查询好友申请列表
	friendRequests, err := l.svcCtx.FriendRequestsModel.ListByUid(l.ctx, in.UserId)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找用户%v的好友申请列表出错，错误信息：%v", in.UserId, err)
	}

	if len(friendRequests) == 0 {
		return &social.FriendPutInListResponse{}, nil
	}

	// 拼装返回数据
	var respList []*social.FriendRequest
	for _, v := range friendRequests {
		respList = append(respList, &social.FriendRequest{
			UserId:       v.UserId,
			ReqUid:       v.ReqUid,
			ReqMsg:       v.ReqMsg.String,
			ReqTime:      v.ReqTime.Unix(),
			HandleResult: int32(v.HandleResult.Int64),
		})
	}

	return &social.FriendPutInListResponse{
		List: respList,
	}, nil
}
