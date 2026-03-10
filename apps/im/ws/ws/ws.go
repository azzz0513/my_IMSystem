package ws

import "my_IMSystem/pkg/constants"

type (
	Msg struct {
		MsgId           string `json:"msgId"`
		constants.MType `mapstructure:"mType"`
		Content         string `mapstructure:"content"`
	}

	Chat struct {
		ConversationId     string `mapstructure:"conversationId"`
		constants.ChatType `mapstructure:"chatType"`
		SenderId           string `mapstructure:"senderId"`
		ReceiverId         string `mapstructure:"receiverId"`
		Msg                `mapstructure:"msg"`
		SendTime           int64 `mapstructure:"sendTime"`
	}

	Push struct {
		MsgId              string `mapstructure:"msgId"`
		ConversationId     string `mapstructure:"conversationId"`
		constants.ChatType `mapstructure:"chatType"`
		SenderId           string   `mapstructure:"senderId"`
		ReceiverId         string   `mapstructure:"receiverId"`
		ReceiverIds        []string `mapstructure:"receiverIds"`
		SendTime           int64    `mapstructure:"sendTime"`

		ReadRecords map[string]string     `mapstructure:"readRecords"`
		ContentType constants.ContentType `mapstructure:"contentType"`

		constants.MType `mapstructure:"mType"`
		Content         string `mapstructure:"content"`
	}

	MarkRead struct {
		constants.ChatType `mapstructure:"chatType"`
		ReceiverId         string   `mapstructure:"receiverId"`
		ConversationId     string   `mapstructure:"conversationId"`
		MsgIds             []string `mapstructure:"msgIds"`
	}
)
