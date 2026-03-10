package handler

import (
	"my_IMSystem/apps/im/ws/internal/handler/conversation"
	"my_IMSystem/apps/im/ws/internal/handler/push"
	"my_IMSystem/apps/im/ws/internal/handler/user"
	"my_IMSystem/apps/im/ws/internal/svc"
	"my_IMSystem/apps/im/ws/websocket"
)

// RegisterHandlers 注册路由处理函数
func RegisterHandlers(srv *websocket.Server, svc *svc.ServiceContext) {
	srv.AddRoutes([]websocket.Route{
		{
			Method:  "user.online",
			Handler: user.Online(svc),
		},
		{
			Method:  "conversation.chat",
			Handler: conversation.Chat(svc),
		},
		{
			Method:  "push",
			Handler: push.Push(svc),
		},
	})
}
