package push

import (
	"my_IMSystem/apps/im/ws/internal/svc"
	"my_IMSystem/apps/im/ws/websocket"
	"my_IMSystem/apps/im/ws/ws"
	"my_IMSystem/pkg/constants"

	"github.com/mitchellh/mapstructure"
)

func Push(svc *svc.ServiceContext) websocket.HandlerFunc {
	return func(srv *websocket.Server, conn *websocket.Conn, msg *websocket.Message) {
		var data ws.Push
		// 将消息内容解析到data结构体中
		if err := mapstructure.Decode(msg.Data, &data); err != nil {
			srv.Send(websocket.NewErrMessage(err))
			return
		}

		switch data.ChatType {
		case constants.SingleChat:
			// 处理单聊消息
			single(srv, &data, data.ReceiverId)
		case constants.GroupChat:
			// 处理群聊消息
			group(srv, &data)
		}
	}
}

func single(srv *websocket.Server, data *ws.Push, receiverId string) error {
	// 得到发送的目标
	rconn := srv.GetConn(receiverId)
	if rconn == nil {
		// 目标不在线
		return nil
	}

	srv.Infof("push msg %v", data)

	// 发送消息给目标用户
	err := srv.Send(websocket.NewMessage(data.SenderId, &ws.Chat{
		ConversationId: data.ConversationId,
		ChatType:       data.ChatType,
		Msg: ws.Msg{
			MType:   data.MType,
			MsgId:   data.MsgId,
			Content: data.Content,
		},
		SendTime: data.SendTime,
	}), rconn...)
	return err
}

func group(srv *websocket.Server, data *ws.Push) error {
	// 遍历所有的接收者ID，逐个发送消息
	for _, id := range data.ReceiverIds {
		// 使用闭包捕获id变量
		// 假如是直接使用id变量，可能会因为循环的继续而导致id值变化
		// 通过闭包传参的方式，可以确保每次调用时使用的是当前循环的id值
		func(id string) {
			// 异步发送消息，避免阻塞
			srv.Schedule(func() {
				single(srv, data, id)
			})
		}(id)
	}
	return nil
}
