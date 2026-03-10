package msgTransfer

import (
	"context"
	"my_IMSystem/apps/im/ws/websocket"
	"my_IMSystem/apps/im/ws/ws"
	"my_IMSystem/apps/social/rpc/socialclient"
	"my_IMSystem/apps/task/mq/internal/svc"
	"my_IMSystem/pkg/constants"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type baseMsgTransfer struct {
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewBaseMsgTransfer(svcCtx *svc.ServiceContext) *baseMsgTransfer {
	return &baseMsgTransfer{
		svcCtx: svcCtx,
		Logger: logx.WithContext(context.Background()),
	}
}

func (b *baseMsgTransfer) Transfer(ctx context.Context, data *ws.Push) (err error) {
	switch data.ChatType {
	case constants.SingleChat:
		err = b.single(ctx, data)
	case constants.GroupChat:
		err = b.group(ctx, data)
	}
	return
}

func (m *baseMsgTransfer) single(ctx context.Context, data *ws.Push) (err error) {
	// 推送消息
	return m.svcCtx.WsClient.Send(websocket.Message{
		FrameType: websocket.FrameData,
		Method:    "push",
		FromId:    constants.SYSTEM_ROOT_UID,
		Data:      data,
	})
}

func (m *baseMsgTransfer) group(ctx context.Context, data *ws.Push) (err error) {
	// 查询群成员
	var members *socialclient.GroupMemberListResp
	for i := 0; i < 3; i++ {
		members, err = m.svcCtx.Social.GroupMemberList(ctx, &socialclient.GroupMemberListRequest{
			GroupId: data.ReceiverId,
		})
		if err == nil {
			break
		}
		m.Errorf("GroupMemberList failed, retrying... %v", err)
		time.Sleep(time.Second)
	}
	if err != nil {
		return err
	}

	// 设置接收者列表
	data.ReceiverIds = make([]string, 0, len(members.List))
	for _, member := range members.List {
		if member.UserId == data.SenderId {
			continue
		}

		data.ReceiverIds = append(data.ReceiverIds, member.UserId)
	}

	// 推送消息
	return m.svcCtx.WsClient.Send(websocket.Message{
		FrameType: websocket.FrameData,
		Method:    "push",
		FromId:    constants.SYSTEM_ROOT_UID,
		Data:      data,
	})
}
