package logic

import (
	"context"
	"my_IMSystem/apps/im/immodels"
	"my_IMSystem/pkg/constants"
	"my_IMSystem/pkg/xerr"

	"my_IMSystem/apps/im/rpc/im"
	"my_IMSystem/apps/im/rpc/internal/svc"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type CreateGroupConversationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateGroupConversationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateGroupConversationLogic {
	return &CreateGroupConversationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateGroupConversationLogic) CreateGroupConversation(in *im.CreateGroupConversationReq) (*im.CreateGroupConversationResp, error) {
	res := &im.CreateGroupConversationResp{}

	_, err := l.svcCtx.ConversationModel.FindOneByConversationId(l.ctx, in.GroupId)
	if err == nil {
		// 会话已存在，直接返回
		return res, nil
	}
	if err != immodels.ErrNotFound {
		// 其他错误
		return nil, errors.Wrapf(xerr.NewDBErr(), "CreateGroupConversation FindOne err: %v, groupId: %s", err, in.GroupId)
	}

	// 会话不存在，创建新会话
	err = l.svcCtx.ConversationModel.Insert(l.ctx, &immodels.Conversation{
		ConversationId: in.GroupId,
		ChatType:       constants.GroupChat,
	})
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "CreateGroupConversation Insert err: %v", err)
	}

	// 设置用户的会话列表
	_, err = NewSetUpUserConversationLogic(l.ctx, l.svcCtx).SetUpUserConversation(&im.SetUpUserConversationReq{
		SenderId:   in.CreateId,
		ReceiverId: in.GroupId,
		ChatType:   int32(constants.GroupChat),
	})
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "CreateGroupConversation SetUpUserConversation err: %v", err)
	}

	return &im.CreateGroupConversationResp{}, nil
}
