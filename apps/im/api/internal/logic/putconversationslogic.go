package logic

import (
	"context"
	"my_IMSystem/apps/im/rpc/imclient"
	"my_IMSystem/pkg/ctxdata"

	"my_IMSystem/apps/im/api/internal/svc"
	"my_IMSystem/apps/im/api/internal/types"

	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logx"
)

type PutConversationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新会话
func NewPutConversationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutConversationsLogic {
	return &PutConversationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PutConversationsLogic) PutConversations(req *types.PutConversationsReq) (resp *types.PutConversationsResp, err error) {
	uid := ctxdata.GetUid(l.ctx)

	var conversationList map[string]*imclient.Conversation
	if err = copier.Copy(&conversationList, req.ConversationList); err != nil {
		return
	}

	_, err = l.svcCtx.Im.PutConversations(l.ctx, &imclient.PutConversationsReq{
		UserId:           uid,
		ConversationList: conversationList,
	})

	return
}
