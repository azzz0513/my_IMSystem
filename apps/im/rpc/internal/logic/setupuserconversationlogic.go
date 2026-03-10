package logic

import (
	"context"
	"my_IMSystem/apps/im/immodels"
	"my_IMSystem/apps/im/rpc/im"
	"my_IMSystem/apps/im/rpc/internal/svc"
	"my_IMSystem/pkg/constants"
	"my_IMSystem/pkg/wuid"
	"my_IMSystem/pkg/xerr"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type SetUpUserConversationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetUpUserConversationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetUpUserConversationLogic {
	return &SetUpUserConversationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// SetUpUserConversation 建立会话: 群聊, 私聊
func (l *SetUpUserConversationLogic) SetUpUserConversation(in *im.SetUpUserConversationReq) (*im.SetUpUserConversationResp, error) {
	switch constants.ChatType(in.ChatType) {
	case constants.SingleChat:
		// 生成会话的id
		conversationId := wuid.CombineId(in.SenderId, in.ReceiverId)
		// 验证是否建立过会话
		conversation, err := l.svcCtx.ConversationModel.FindOneByConversationId(l.ctx, conversationId)
		if err != nil {
			if err == immodels.ErrNotFound {
				// 未建立过会话
				// 建立会话
				err = l.svcCtx.ConversationModel.Insert(l.ctx, &immodels.Conversation{
					ConversationId: conversationId,
					ChatType:       constants.SingleChat,
				})
				if err != nil {
					return nil, errors.Wrapf(xerr.NewDBErr(), "ConversationModel Insert err %v", err)
				}
			}
		} else {
			if conversation != nil {
				// 已经建立过会话
				return nil, errors.Wrapf(xerr.NewDBErr(), "single chat conversation already exists, err %v, conversationId %v", err, conversationId)
			}
		}

		// 建立两者的会话
		err = l.setupUserConversation(conversationId, in.SenderId, in.ReceiverId, constants.SingleChat, true)
		if err != nil {
			return nil, err
		}
		err = l.setupUserConversation(conversationId, in.ReceiverId, in.SenderId, constants.SingleChat, false)
		if err != nil {
			return nil, err
		}
	case constants.GroupChat:
		err := l.setupUserConversation(in.ReceiverId, in.SenderId, in.ReceiverId, constants.SingleChat, true)
		if err != nil {
			return nil, err
		}
	}

	return &im.SetUpUserConversationResp{}, nil
}

func (l *SetUpUserConversationLogic) setupUserConversation(conversationId, userId, receiverId string, chatType constants.ChatType, isShow bool) error {
	// 用户的会话列表
	conversations, err := l.svcCtx.ConversationsModel.FindByUserId(l.ctx, userId)
	if err != nil {
		if err == immodels.ErrNotFound {
			// 未建立过会话列表
			conversations = &immodels.Conversations{
				ID:               bson.NewObjectID(),
				UserId:           userId,
				ConversationList: make(map[string]*immodels.Conversation),
			}
		} else {
			return errors.Wrapf(xerr.NewDBErr(), "ConversationsModel FindById err %v, req %v", err, userId)
		}
	}

	// 更新会话记录
	if _, ok := conversations.ConversationList[conversationId]; ok {
		// 已经存在会话记录
		return nil
	}

	// 添加会话记录
	conversations.ConversationList[conversationId] = &immodels.Conversation{
		ConversationId: conversationId,
		ChatType:       constants.SingleChat,
		IsShow:         isShow,
	}

	// 更新数据库
	_, err = l.svcCtx.ConversationsModel.NewUpdate(l.ctx, conversations)
	if err != nil {
		return errors.Wrapf(xerr.NewDBErr(), "ConversationsModel Update err %v, req %v", err, conversations)
	}
	return nil
}
