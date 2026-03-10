package user

import (
	"my_IMSystem/apps/im/ws/internal/svc"
	websocketx "my_IMSystem/apps/im/ws/websocket"
)

// Online 获取在线用户列表
func Online(svc *svc.ServiceContext) websocketx.HandlerFunc {
	return func(srv *websocketx.Server, conn *websocketx.Conn, msg *websocketx.Message) {
		uids := srv.GetUsers()
		u := srv.GetUsers(conn)
		err := srv.Send(websocketx.NewMessage(u[0], uids), conn)
		if err != nil {
			srv.Info("err: ", err)
		}
	}
}
