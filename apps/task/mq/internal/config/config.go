package config

import (
	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	service.ServiceConf

	ListenOn        string
	MsgChatTransfer kq.KqConf // 用于处理im通信消息内容
	MsgReadTransfer kq.KqConf // 用于处理im消息已读回执

	Redisx redis.RedisConf
	Mongo  struct {
		Url string
		Db  string
	}

	MsgReadHandler struct {
		GroupMsgReadHandler          int
		GroupMsgReadRecordDelayTime  int64
		GroupMsgReadRecordDelayCount int
	}

	SocialRpc zrpc.RpcClientConf

	Ws struct {
		Host string
	}
}
