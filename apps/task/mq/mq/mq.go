package mq

import "my_IMSystem/pkg/constants"

// MsgChatTransfer 聊天消息传输
type MsgChatTransfer struct {
	MsgId string `json:"msgId"`

	ConversationId     string `json:"conversationId"`
	constants.ChatType `json:"chatType"`
	SenderId           string   `json:"senderId"`
	ReceiverId         string   `json:"receiverId"`
	ReceiverIds        []string `json:"receiverIds"`
	SendTime           int64    `json:"sendTime"`

	constants.MType `json:"mType"`
	Content         string `json:"content"`
}

// MsgMarkRead 标记消息已读
type MsgMarkRead struct {
	constants.ChatType `json:"chatType"`
	ConversationId     string   `json:"conversationId"`
	SenderId           string   `json:"senderId"`
	ReceiverId         string   `json:"receiverId"`
	MsgIds             []string `json:"msgIds"`
}
