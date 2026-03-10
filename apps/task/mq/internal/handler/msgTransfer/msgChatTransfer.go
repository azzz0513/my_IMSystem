package msgTransfer

import (
	"context"
	"encoding/json"
	"fmt"
	"my_IMSystem/apps/im/immodels"
	"my_IMSystem/apps/im/ws/ws"
	"my_IMSystem/apps/task/mq/internal/svc"
	"my_IMSystem/apps/task/mq/mq"
	"my_IMSystem/pkg/bitmap"
)

type MsgChatTransfer struct {
	*baseMsgTransfer
}

func NewMsgChatTransfer(svcCtx *svc.ServiceContext) *MsgChatTransfer {
	return &MsgChatTransfer{
		baseMsgTransfer: NewBaseMsgTransfer(svcCtx),
	}
}

// Consume 从kafka中消费消息
func (m *MsgChatTransfer) Consume(ctx context.Context, key, value string) error {
	fmt.Println("key: ", key, " value: ", value)

	var data mq.MsgChatTransfer
	ctx = context.Background()

	if err := json.Unmarshal([]byte(value), &data); err != nil {
		return err
	}

	// 记录数据
	if err := m.addChatLog(ctx, &data); err != nil {
		return err
	}

	return m.Transfer(ctx, &ws.Push{
		ConversationId: data.ConversationId,
		ChatType:       data.ChatType,
		SenderId:       data.SenderId,
		ReceiverId:     data.ReceiverId,
		ReceiverIds:    data.ReceiverIds,
		SendTime:       data.SendTime,
		MType:          data.MType,
		MsgId:          data.MsgId,
		Content:        data.Content,
	})
}

// addChatLog 添加聊天记录
func (m *MsgChatTransfer) addChatLog(ctx context.Context, data *mq.MsgChatTransfer) error {
	// 幂等性检查：先查询该 MsgId 是否已存在
	existLog, err := m.svcCtx.ChatLogModel.FindByMsgId(ctx, data.MsgId)
	if err == nil && existLog != nil {
		// 消息已存在，直接返回成功（幂等）
		return nil
	}

	// 记录新消息
	chatLog := immodels.ChatLog{
		ConversationId: data.ConversationId,
		MsgId:          data.MsgId, // 赋值 MsgId
		SenderId:       data.SenderId,
		ReceiverId:     data.ReceiverId,
		ChatType:       data.ChatType,
		MsgFrom:        0,
		MsgType:        data.MType,
		MsgContent:     data.Content,
		SendTime:       data.SendTime,
	}

	// 设置已读记录，发送者默认已读
	readRecords := bitmap.NewBitmap(0)
	readRecords.Set(chatLog.SenderId)
	chatLog.ReadRecords = readRecords.Export()

	err = m.svcCtx.ChatLogModel.Insert(ctx, &chatLog)
	if err != nil {
		return err
	}

	// 更新会话的最后一条消息
	return m.svcCtx.ConversationModel.UpdateMsg(ctx, &chatLog)
}
