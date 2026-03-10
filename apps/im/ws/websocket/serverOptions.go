package websocket

import "time"

// ServerOptions 定义了WebSocket服务器的配置选项函数类型
type ServerOptions func(opt *ServerOption)

// ServerOption 定义了WebSocket服务器的配置选项
type ServerOption struct {
	Authentication

	ack        AckType       // ack模式
	ackTimeout time.Duration // ack超时时间

	pattern string

	maxConnectionIdle time.Duration
	sendErrCount      int

	concurrency int
}

// NewServerOption 创建一个新的ServerOption实例，并应用提供的选项
func NewServerOption(opts ...ServerOptions) ServerOption {
	// 设置默认选项
	o := ServerOption{
		Authentication:    new(authentication),
		maxConnectionIdle: defaultMaxConnectionIdle,
		sendErrCount:      defaultSendErrCount,
		ackTimeout:        defaultAckTimeout,
		pattern:           "/ws",
		concurrency:       defaultConcurrency,
	}

	// 应用所有选项
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// WithServerAuthentication 设置服务器的认证方式
func WithServerAuthentication(auth Authentication) ServerOptions {
	return func(opt *ServerOption) {
		opt.Authentication = auth
	}
}

// WithServerPattern 设置服务器的路径模式
func WithServerPattern(pattern string) ServerOptions {
	return func(opt *ServerOption) {
		opt.pattern = pattern
	}
}

// WithMaxConnectionIdle 设置连接的最大空闲时间
func WithMaxConnectionIdle(d time.Duration) ServerOptions {
	return func(opt *ServerOption) {
		if d <= 0 {
			return
		}
		opt.maxConnectionIdle = d
	}
}

// WithServerAck 设置服务器的ack模式
func WithServerAck(ack AckType) ServerOptions {
	return func(opt *ServerOption) {
		opt.ack = ack
	}
}
