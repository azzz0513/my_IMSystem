package logic

import (
	"context"
	"database/sql"
	"my_IMSystem/apps/social/models"
	"my_IMSystem/pkg/constants"
	"my_IMSystem/pkg/xerr"
	"time"

	"my_IMSystem/apps/social/rpc/internal/svc"
	"my_IMSystem/apps/social/rpc/social"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type FriendPutInLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFriendPutInLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FriendPutInLogic {
	return &FriendPutInLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// FriendPutIn 向指定用户发起好友申请
func (l *FriendPutInLogic) FriendPutIn(in *social.FriendPutInRequest) (*social.FriendPutInResponse, error) {
	// 验证申请人是否与目标是好友关系
	friends, err := l.svcCtx.FriendsModel.FindByUidAndFid(l.ctx, in.UserId, in.ReqUid)
	if err != nil && err != models.ErrNotFound {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找用户%v与用户%v好友关系出错，错误信息：%v", in.UserId, in.ReqUid, err)
	}
	if friends != nil {
		return &social.FriendPutInResponse{}, nil
	}

	// 是否已经有过申请，申请是不成功，没有完成
	friendReqs, err := l.svcCtx.FriendRequestsModel.FindByReqUidAndUid(l.ctx, in.ReqUid, in.UserId)
	if err != nil && err != models.ErrNotFound {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找用户%v对用户%v的好友申请记录出错，错误信息：%v", in.ReqUid, in.UserId, err)
	}
	if friendReqs != nil {
		return &social.FriendPutInResponse{}, nil
	}
	// 创建申请记录
	_, err = l.svcCtx.FriendRequestsModel.Insert(l.ctx, &models.FriendRequests{
		UserId: in.UserId,
		ReqUid: in.ReqUid,
		ReqMsg: sql.NullString{
			String: in.ReqMsg,
			Valid:  true,
		},
		ReqTime: time.Unix(in.ReqTime, 0),
		HandleResult: sql.NullInt64{
			Int64: int64(constants.NoHandleResult),
			Valid: true,
		},
	})
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "新增用户%v对用户%v的好友申请记录出错，错误信息：%v", in.ReqUid, in.UserId, err)
	}

	return &social.FriendPutInResponse{}, nil
}
