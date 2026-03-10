package conversation

import (
	"my_IMSystem/apps/im/ws/internal/svc"
	"my_IMSystem/apps/im/ws/websocket"
	"my_IMSystem/apps/im/ws/ws"
	"my_IMSystem/apps/task/mq/mq"
	"my_IMSystem/pkg/constants"
	"my_IMSystem/pkg/wuid"
	"time"

	"github.com/mitchellh/mapstructure"
)

func Chat(svc *svc.ServiceContext) websocket.HandlerFunc {
	return func(srv *websocket.Server, conn *websocket.Conn, msg *websocket.Message) {
		var data ws.Chat
		if err := mapstructure.Decode(msg.Data, &data); err != nil {
			srv.Send(websocket.NewErrMessage(err), conn)
			return
		}

		if data.ConversationId == "" {
			// 对消息进行处理
			switch data.ChatType {
			case constants.SingleChat:
				// 处理私聊消息
				data.ConversationId = wuid.CombineId(conn.Uid, data.ReceiverId)
			case constants.GroupChat:
				data.ConversationId = data.ReceiverId
			}
		}

		err := svc.MsgChatTransferClient.Push(&mq.MsgChatTransfer{
			MsgId:          msg.Id,
			ConversationId: data.ConversationId,
			ChatType:       data.ChatType,
			SenderId:       conn.Uid,
			ReceiverId:     data.ReceiverId,
			SendTime:       time.Now().UnixMilli(),
			MType:          data.Msg.MType,
			Content:        data.Msg.Content,
		})
		if err != nil {
			srv.Send(websocket.NewErrMessage(err), conn)
			return
		}
	}
}
