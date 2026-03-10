package logic

import (
	"context"
	"my_IMSystem/apps/social/models"
	"my_IMSystem/pkg/constants"
	"my_IMSystem/pkg/xerr"

	"my_IMSystem/apps/social/rpc/internal/svc"
	"my_IMSystem/apps/social/rpc/social"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var (
	ErrFriendRequestHandled = xerr.New(xerr.SERVER_COMMON_ERROR, "好友申请已处理")
	ErrFriendRequestRefused = xerr.New(xerr.SERVER_COMMON_ERROR, "好友申请已被拒绝")
)

type FriendPutInHandleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFriendPutInHandleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FriendPutInHandleLogic {
	return &FriendPutInHandleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// FriendPutInHandle 处理好友申请
func (l *FriendPutInHandleLogic) FriendPutInHandle(in *social.FriendPutInHandleRequest) (*social.FriendPutInHandleResponse, error) {
	// 获取好友申请记录
	friendReq, err := l.svcCtx.FriendRequestsModel.FindOne(l.ctx, uint64(in.FriendRequestId))
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找好友申请记录%v出错，错误信息：%v", in.FriendRequestId, err)
	}

	// 验证是否有处理
	// 将int64 类型的整数强制转换为 constants.HandlerResult 类型
	switch constants.HandleResult(friendReq.HandleResult.Int64) {
	case constants.PassHandleResult:
		return nil, errors.WithStack(ErrFriendRequestHandled)
	case constants.RefuseHandleResult:

		return nil, errors.WithStack(ErrFriendRequestRefused)
	}

	friendReq.HandleResult.Int64 = int64(in.HandleResult)
	// 修改申请结果，通过建立两条好友关系记录
	err = l.svcCtx.FriendRequestsModel.Trans(l.ctx, func(ctx context.Context, session sqlx.Session) error {
		if err := l.svcCtx.FriendRequestsModel.UpdateBySession(l.ctx, session, friendReq); err != nil {
			return errors.Wrapf(xerr.NewDBErr(), "更新好友申请记录%v出错，错误信息：%v", in.FriendRequestId, err)
		}
		if constants.HandleResult(in.HandleResult) != constants.PassHandleResult {
			return nil
		}
		// 建立好友关系
		friends := []*models.Friends{
			{
				UserId:    friendReq.UserId,
				FriendUid: friendReq.ReqUid,
			}, {
				UserId:    friendReq.ReqUid,
				FriendUid: friendReq.UserId,
			},
		}

		_, err := l.svcCtx.FriendsModel.InsertBySession(l.ctx, session, friends...)
		if err != nil {
			return errors.Wrapf(xerr.NewDBErr(), "新增好友关系记录出错，错误信息：%v", err)
		}
		return nil
	})

	return &social.FriendPutInHandleResponse{}, nil
}
