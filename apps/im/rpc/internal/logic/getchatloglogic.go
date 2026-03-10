package logic

import (
	"context"
	"my_IMSystem/pkg/xerr"

	"my_IMSystem/apps/im/rpc/im"
	"my_IMSystem/apps/im/rpc/internal/svc"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type GetChatLogLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetChatLogLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetChatLogLogic {
	return &GetChatLogLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetChatLog 获取会话记录
func (l *GetChatLogLogic) GetChatLog(in *im.GetChatLogReq) (*im.GetChatLogResp, error) {
	// 根据id获取聊天记录
	if in.MsgId != "" {
		chatLog, err := l.svcCtx.ChatLogModel.FindOne(l.ctx, in.MsgId)
		if err != nil {
			return nil, errors.Wrapf(xerr.NewDBErr(), "find chatlog by msgId err %v, req %v", err, in.MsgId)
		}
		return &im.GetChatLogResp{
			List: []*im.ChatLog{
				{
					Id:             chatLog.ID.Hex(),
					ConversationId: chatLog.ConversationId,
					SenderId:       chatLog.SenderId,
					ReceiverId:     chatLog.ReceiverId,
					MsgType:        int32(chatLog.MsgType),
					MsgContent:     chatLog.MsgContent,
					ChatType:       int32(chatLog.ChatType),
					SendTime:       chatLog.SendTime,
				},
			},
		}, nil
	}

	// 根据时间段分段查询
	data, err := l.svcCtx.ChatLogModel.ListBySendTime(l.ctx, in.ConversationId, in.StartSendTime, in.EndSendTime, in.Count)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "list chatlog by sendTime err %v, req %v", err, in)
	}

	// 转换返回结果
	res := make([]*im.ChatLog, 0, len(data))
	for _, chatLog := range data {
		res = append(res, &im.ChatLog{
			Id:             chatLog.ID.Hex(),
			ConversationId: chatLog.ConversationId,
			SenderId:       chatLog.SenderId,
			ReceiverId:     chatLog.ReceiverId,
			MsgType:        int32(chatLog.MsgType),
			MsgContent:     chatLog.MsgContent,
			ChatType:       int32(chatLog.ChatType),
			SendTime:       chatLog.SendTime,
		})
	}

	return &im.GetChatLogResp{
		List: res,
	}, nil
}
