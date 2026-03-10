package immodels

import (
	"my_IMSystem/pkg/constants"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// ChatLog 聊天记录
type ChatLog struct {
	ID bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`

	ConversationId string             `bson:"conversationId"` // 会话ID，通过发送id和接收id生成
	MsgId          string             `bson:"msgId"`          // 消息ID，用于幂等去重
	SenderId       string             `bson:"senderId"`
	ReceiverId     string             `bson:"receiverId"`
	MsgFrom        int                `bson:"msgFrom"` // 1: 用户消息 2: 系统消息
	ChatType       constants.ChatType `bson:"chatType"`
	MsgType        constants.MType    `bson:"msgType"` // 消息类型
	MsgContent     string             `bson:"msgContent"`
	SendTime       int64              `bson:"sendTime"`
	Status         int                `bson:"status"`
	ReadRecords    []byte             `bson:"readRecords"` // 已读记录，存储已读用户ID的二进制数据

	// TODO: File your own fields
	UpdateAt time.Time `bson:"updateAt,omitempty" json:"updateAt,omitempty"`
	CreateAt time.Time `bson:"createAt,omitempty" json:"createAt,omitempty"`
}
