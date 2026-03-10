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

type GroupPutInHandleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 申请进群处理
func NewGroupPutInHandleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupPutInHandleLogic {
	return &GroupPutInHandleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GroupPutInHandleLogic) GroupPutInHandle(req *types.GroupPutInHandleRep) (resp *types.GroupPutInHandleResp, err error) {
	uid := ctxdata.GetUid(l.ctx)

	res, err := l.svcCtx.Social.GroupPutInHandle(l.ctx, &social.GroupPutInHandleRequest{
		GroupRequestId: req.GroupReqId,
		HandleUid:      uid,
		HandleResult:   req.HandleResult,
	})
	if err != nil {
		return nil, err
	}
	if constants.HandleResult(req.HandleResult) != constants.PassHandleResult {
		return
	}

	if res.GroupId == "" {
		return nil, err
	}

	_, err = l.svcCtx.Im.SetUpUserConversation(l.ctx, &imclient.SetUpUserConversationReq{
		SenderId:   uid,
		ReceiverId: res.GroupId,
		ChatType:   int32(constants.GroupChat),
	})

	return
}
