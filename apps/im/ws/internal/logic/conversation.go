package logic

import (
	"context"
	"my_IMSystem/apps/im/immodels"
	"my_IMSystem/apps/im/ws/internal/svc"
	"my_IMSystem/apps/im/ws/websocket"
	"my_IMSystem/apps/im/ws/ws"
	"my_IMSystem/pkg/wuid"
	"time"
)

type Conversation struct {
	ctx    context.Context
	server *websocket.Server
	svc    *svc.ServiceContext
}

// NewConversation 创建新的会话逻辑实例
func NewConversation(ctx context.Context, server *websocket.Server, svc *svc.ServiceContext) *Conversation {
	return &Conversation{
		ctx:    ctx,
		server: server,
		svc:    svc,
	}
}

// SingleChat 处理单聊消息
func (l *Conversation) SingleChat(data *ws.Chat, userId string) error {
	if data.ConversationId == "" {
		data.ConversationId = wuid.CombineId(userId, data.ReceiverId)
	}

	// 记录消息
	chatLog := immodels.ChatLog{
		ConversationId: data.ConversationId,
		SenderId:       userId,
		ReceiverId:     data.ReceiverId,
		ChatType:       data.ChatType,
		MsgFrom:        0,
		MsgType:        data.MType,
		MsgContent:     data.Content,
		SendTime:       time.Now().UnixNano(),
	}
	err := l.svc.ChatLogModel.Insert(l.ctx, &chatLog)
	return err
}
