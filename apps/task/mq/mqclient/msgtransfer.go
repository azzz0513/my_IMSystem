package mqclient

import (
	"context"
	"encoding/json"
	"my_IMSystem/apps/task/mq/mq"

	"github.com/zeromicro/go-queue/kq"
)

type MsgChatTransfer interface {
	Push(msg *mq.MsgChatTransfer) error
}

type MsgChatTransferClient struct {
	pusher *kq.Pusher
}

func NewMsgChatTransferClient(addr []string, topic string, opts ...kq.PushOption) MsgChatTransferClient {
	return MsgChatTransferClient{
		pusher: kq.NewPusher(addr, topic, opts...),
	}
}

// Push 推送消息到kafka
func (c *MsgChatTransferClient) Push(msg *mq.MsgChatTransfer) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// 将消息发送到kafka
	return c.pusher.Push(context.Background(), string(body))
}
