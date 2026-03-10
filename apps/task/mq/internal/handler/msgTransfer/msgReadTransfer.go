package msgTransfer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"my_IMSystem/apps/im/ws/ws"
	"my_IMSystem/apps/task/mq/internal/svc"
	"my_IMSystem/apps/task/mq/mq"
	"my_IMSystem/pkg/bitmap"
	"my_IMSystem/pkg/constants"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/stores/cache"
)

var (
	GroupMsgReadRecordDelayTime  = time.Second
	GroupMsgReadRecordDelayCount = 10
)

const (
	GroupMsgReadHandlerAtTransfer = iota
	GroupMsgReadHandlerDelayTransfer
)

type MsgReadTransfer struct {
	*baseMsgTransfer

	cache.Cache

	mu sync.Mutex

	groupMsgs map[string]*groupMsgRead
	pushCh    chan *ws.Push
}

func NewMsgReadTransfer(svcCtx *svc.ServiceContext) *MsgReadTransfer {
	m := &MsgReadTransfer{
		baseMsgTransfer: NewBaseMsgTransfer(svcCtx),
		groupMsgs:       make(map[string]*groupMsgRead, 1),
		pushCh:          make(chan *ws.Push, 1),
	}

	if svcCtx.Config.MsgReadHandler.GroupMsgReadHandler != GroupMsgReadHandlerAtTransfer {
		if svcCtx.Config.MsgReadHandler.GroupMsgReadRecordDelayCount > 0 {
			GroupMsgReadRecordDelayCount = svcCtx.Config.MsgReadHandler.GroupMsgReadRecordDelayCount
		}

		if svcCtx.Config.MsgReadHandler.GroupMsgReadRecordDelayTime > 0 {
			GroupMsgReadRecordDelayTime = time.Duration(svcCtx.Config.MsgReadHandler.GroupMsgReadRecordDelayTime)
		}
	}

	go m.transfer()

	return m
}

func (m *MsgReadTransfer) Consume(ctx context.Context, key, value string) error {
	m.Info("MsgReadTransfer consume msg", "key", string(key), "value", string(value))
	var data mq.MsgMarkRead
	ctx = context.Background()

	if err := json.Unmarshal([]byte(value), &data); err != nil {
		return err
	}

	// 业务处理
	readRecords, err := m.UpdateChatLogRead(ctx, &data)
	if err != nil {
		return err
	}
	// map[消息id]已读记录：map[string]string

	push := &ws.Push{
		ConversationId: data.ConversationId,
		ChatType:       data.ChatType,
		SenderId:       data.SenderId,
		ReceiverId:     data.ReceiverId,
		ContentType:    constants.ContentMarkRead,
		ReadRecords:    readRecords,
	}

	switch data.ChatType {
	case constants.SingleChat:
		// 私聊，直接推送
		m.pushCh <- push
	case constants.GroupChat:
		// 群聊，判断是否开启合并消息处理
		if m.svcCtx.Config.MsgReadHandler.GroupMsgReadHandler == GroupMsgReadHandlerAtTransfer {
			m.pushCh <- push
		}

		m.mu.Lock()
		defer m.mu.Unlock()

		push.SenderId = ""

		if _, ok := m.groupMsgs[push.ConversationId]; !ok {
			m.Infof("merge push %v", push.ConversationId)
			// 有记录，合并消息
			m.groupMsgs[push.ConversationId].mergePush(push)
		} else {
			m.Infof("newGroupMsgRead push %v", push.ConversationId)
			// 没有记录，新建
			m.groupMsgs[push.ConversationId] = newGroupMsgRead(push, m.pushCh)
		}
	}

	return nil
}

func (m *MsgReadTransfer) UpdateChatLogRead(ctx context.Context, data *mq.MsgMarkRead) (map[string]string, error) {
	res := make(map[string]string)

	chatLogs, err := m.svcCtx.ChatLogModel.ListByMsgIds(ctx, data.MsgIds)
	if err != nil {
		return nil, err
	}

	// 处理已读
	for _, chatLog := range chatLogs {
		switch chatLog.ChatType {
		case constants.SingleChat:
			chatLog.ReadRecords = []byte{1}
		case constants.GroupChat:
			readRecords := bitmap.Load(chatLog.ReadRecords)
			readRecords.Set(data.SenderId)
			chatLog.ReadRecords = readRecords.Export()
		}

		res[chatLog.ID.Hex()] = base64.StdEncoding.EncodeToString(chatLog.ReadRecords)
		err = m.svcCtx.ChatLogModel.UpdateMarkRead(ctx, chatLog.ID, chatLog.ReadRecords)
		if err != nil {
			return nil, err
		}
	}
	return res, nil
}

func (m *MsgReadTransfer) transfer() {
	for push := range m.pushCh {
		if push.ReceiverId != "" || len(push.ReceiverIds) > 0 {
			if err := m.Transfer(context.Background(), push); err != nil {
				m.Error("MsgReadTransfer transfer push msg failed", "err", err.Error())
			}
		}

		if push.ChatType == constants.SingleChat {
			continue
		}

		if m.svcCtx.Config.MsgReadHandler.GroupMsgReadHandler == GroupMsgReadHandlerAtTransfer {
			continue
		}

		// 清空数据
		m.mu.Lock()
		if _, ok := m.groupMsgs[push.ConversationId]; ok && m.groupMsgs[push.ConversationId].IsIdle() {
			m.groupMsgs[push.ConversationId].clear()
			delete(m.groupMsgs, push.ConversationId)
		}

		m.mu.Unlock()
	}
}
