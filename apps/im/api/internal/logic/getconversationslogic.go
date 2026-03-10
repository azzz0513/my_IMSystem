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

type GetConversationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取会话
func NewGetConversationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConversationsLogic {
	return &GetConversationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetConversationsLogic) GetConversations(req *types.GetConversationsReq) (resp *types.GetConversationsResp, err error) {
	uid := ctxdata.GetUid(l.ctx)

	data, err := l.svcCtx.Im.GetConversations(l.ctx, &imclient.GetConversationsReq{
		UserId: uid,
	})
	if err != nil {
		return nil, err
	}

	resp = new(types.GetConversationsResp)
	if err = copier.Copy(resp, data); err != nil {
		return nil, err
	}

	return
}
