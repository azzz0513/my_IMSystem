package websocket

import (
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Conn struct {
	idleMu sync.Mutex

	Uid string

	*websocket.Conn
	s *Server

	idle              time.Time     // 连接的最后活动时间
	maxConnectionIdle time.Duration // 连接的最大空闲时间

	msgMu          sync.Mutex
	readMessage    []*Message
	readMessageSeq map[string]*Message
	message        chan *Message

	done chan struct{}
}

// NewConn 创建连接并启动心跳检测协程
func NewConn(s *Server, w http.ResponseWriter, r *http.Request) *Conn {
	var responseHeader http.Header
	if protocol := r.Header.Get("Sec-WebSocket-Protocol"); protocol != "" {
		responseHeader = http.Header{
			"Sec-WebSocket-Protocol": []string{protocol},
		}
	}

	// 将HTTP连接升级为WebSocket连接
	c, err := s.upgrader.Upgrade(w, r, responseHeader)

	if err != nil {
		s.Errorf("upgrade websocket error: %v", err)
		return nil
	}

	// 创建Conn实例
	conn := &Conn{
		Conn:              c,
		s:                 s,
		idle:              time.Now(),
		maxConnectionIdle: s.opt.maxConnectionIdle,
		readMessage:       make([]*Message, 0, 2),
		readMessageSeq:    make(map[string]*Message, 2),
		message:           make(chan *Message, 1),
		done:              make(chan struct{}),
	}

	// 启动心跳检测协程
	go conn.keepalive()
	return conn
}

// appendMsgMq 将消息添加到连接的读消息队列中，处理ack确认逻辑
func (c *Conn) appendMsgMq(msg *Message) {
	c.msgMu.Lock()
	defer c.msgMu.Unlock()

	// 读队列中
	if m, ok := c.readMessageSeq[msg.Id]; ok {
		// 消息id存在
		// 已经存在消息记录，该消息已经有ack的确认
		if len(c.readMessage) == 0 {
			// 队列中没有该消息
			return
		}

		// 比较ack序列号，防止处理旧的或重复的ack
		// msg.AckSeq 大于已存在的ack序列，说明是新的ack确认
		if m.AckSeq >= msg.AckSeq {
			// 数据已经被处理了，所以属于重复了
			return
		}
		// 更新ack确认
		c.readMessageSeq[msg.Id] = msg
		return
	}

	// 消息id不存在，说明是一个全新的需要处理的业务消息
	// 避免客户端重复发送多余的ack消息
	if msg.FrameType == FrameAck {
		// ack消息不在队列中，说明已经被处理过了，直接丢弃
		return
	}

	// 将新消息入队
	c.readMessage = append(c.readMessage, msg)
	c.readMessageSeq[msg.Id] = msg
}

// ReadMessage 重写ReadMessage方法以更新连接的空闲时间
func (c *Conn) ReadMessage() (messageType int, p []byte, err error) {
	// 读取消息
	messageType, p, err = c.Conn.ReadMessage()
	c.idleMu.Lock()
	defer c.idleMu.Unlock()
	// 更新空闲时间
	c.idle = time.Now()
	return
}

// WriteMessage 重写WriteMessage方法以更新连接的空闲时间
func (c *Conn) WriteMessage(messageType int, data []byte) error {
	c.idleMu.Lock()
	defer c.idleMu.Unlock()
	// 写入消息
	err := c.Conn.WriteMessage(messageType, data)
	// 更新空闲时间
	c.idle = time.Now()
	return err
}

// Close 重写Close方法以确保关闭done通道
func (c *Conn) Close() error {
	select {
	case <-c.done:
	default:
		close(c.done)
	}

	// 关闭底层连接
	return c.Conn.Close()
}

// keepalive 监测连接的空闲状态，并在达到最大空闲时间后关闭连接
func (c *Conn) keepalive() {
	// 设置定时器
	idleTimer := time.NewTimer(c.maxConnectionIdle)
	defer func() {
		idleTimer.Stop()
	}()

	for {
		select {
		case <-idleTimer.C:
			// 定时器触发，进行空闲检查
			c.idleMu.Lock()
			idle := c.idle
			if idle.IsZero() { // 连接是非空闲的（最近有读活动）
				c.idleMu.Unlock()
				// 重置定时器，继续监测
				idleTimer.Reset(c.maxConnectionIdle)
				continue
			}
			val := c.maxConnectionIdle - time.Since(idle)
			c.idleMu.Unlock()
			if val <= 0 {
				// 空闲超时，关闭连接
				c.s.CloseConn(c)
				return
			}
			idleTimer.Reset(val)
		case <-c.done:
			return
		}
	}
}
