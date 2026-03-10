package constants

// MType 消息类型
type MType int

const (
	TextMType MType = 1 + iota
)

// ChatType 聊天类型
type ChatType int

const (
	SingleChat ChatType = 1 + iota
	GroupChat
)

// ContentType 内容类型
type ContentType int

const (
	ContentChatMsg = 1 + iota
	ContentMarkRead
)
