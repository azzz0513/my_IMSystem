package handler

import (
	"my_IMSystem/apps/task/mq/internal/handler/msgTransfer"
	"my_IMSystem/apps/task/mq/internal/svc"

	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/service"
)

// Listen 消费者集合
type Listen struct {
	svc *svc.ServiceContext
}

// NewListen 创建消费者集合
func NewListen(svc *svc.ServiceContext) *Listen {
	return &Listen{
		svc: svc,
	}
}

// Services 获取所有需要启动的服务
func (l *Listen) Services() []service.Service {
	return []service.Service{
		// TODO: 此处可以加载多个消费者
		kq.MustNewQueue(l.svc.Config.MsgChatTransfer, msgTransfer.NewMsgChatTransfer(l.svc)),
		kq.MustNewQueue(l.svc.Config.MsgReadTransfer, msgTransfer.NewMsgReadTransfer(l.svc)),
	}
}
