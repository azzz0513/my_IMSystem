package websocket

import (
	"encoding/json"
	"net/url"

	"github.com/gorilla/websocket"
)

type Client interface {
	Close() error

	Send(v any) error
	Read(v any) error
}

type client struct {
	*websocket.Conn
	host string

	opt dailOption
}

// NewClient 创建websocket客户端
func NewClient(host string, opts ...DailOptions) *client {
	opt := newDailOptions(opts...)
	c := &client{
		Conn: nil,
		host: host,
		opt:  opt,
	}

	// 连接服务器
	conn, err := c.dail()
	if err != nil {
		panic(err)
	}
	c.Conn = conn

	return c
}

// dail 建立连接
func (c *client) dail() (*websocket.Conn, error) {
	u := url.URL{Scheme: "ws", Host: c.host, Path: c.opt.pattern}
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), c.opt.header)
	return conn, err
}

// Send 发送消息
func (c *client) Send(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	err = c.WriteMessage(websocket.TextMessage, data)
	if err == nil {
		return nil
	}

	// TODO: 重连发送
	conn, err := c.dail()
	if err != nil {
		return err
	}
	c.Conn = conn
	return conn.WriteMessage(websocket.TextMessage, data)
}

// Read 读取消息
func (c *client) Read(v any) error {
	_, msg, err := c.Conn.ReadMessage()
	if err != nil {
		return err
	}
	return json.Unmarshal(msg, v)
}
