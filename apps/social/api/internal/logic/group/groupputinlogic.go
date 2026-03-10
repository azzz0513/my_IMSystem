package group

import (
	"context"
	"my_IMSystem/apps/im/rpc/imclient"
	"my_IMSystem/apps/social/rpc/social"
	"my_IMSystem/pkg/constants"
	"my_IMSystem/pkg/ctxdata"

	"my_IMSystem/apps/social/api/internal/svc"
	"my_IMSystem/apps/social/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GroupPutInLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGroupPutInLogic 申请进群
func NewGroupPutInLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupPutInLogic {
	return &GroupPutInLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GroupPutInLogic) GroupPutIn(req *types.GroupPutInRep) (resp *types.GroupPutInResp, err error) {
	// 获取用户Id
	uid := ctxdata.GetUid(l.ctx)

	// 调用RPC申请进群
	res, err := l.svcCtx.Social.GroupPutIn(l.ctx, &social.GroupPutInRequest{
		ReqId:      uid,
		GroupId:    req.GroupId,
		ReqMsg:     req.ReqMsg,
		ReqTime:    req.ReqTime,
		InviterUid: req.InviterUid,
		JoinSource: int32(req.JoinSource),
	})
	if err != nil {
		return nil, err
	}

	if res.GroupId == "" {
		return nil, err
	}

	_, err = l.svcCtx.Im.SetUpUserConversation(l.ctx, &imclient.SetUpUserConversationReq{
		SenderId:   uid,
		ReceiverId: req.GroupId,
		ChatType:   int32(constants.GroupChat),
	})

	return
}
