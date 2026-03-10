package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/threading"
)

type AckType int

const (
	NoAck AckType = iota
	OnlyAck
	RigorAck
)

func (t AckType) ToString() string {
	switch t {
	case OnlyAck:
		return "OnlyAck"
	case RigorAck:
		return "RigorAck"
	default:
		return "NoAck"
	}
}

type Server struct {
	sync.RWMutex // 保护下面的映射

	*threading.TaskRunner

	opt            *ServerOption
	authentication Authentication

	routes     map[string]HandlerFunc // 路由表，key为方法名，value为处理函数
	addr       string                 // 监听地址
	pattern    string                 // 路径模式
	connToUser map[*Conn]string       // 连接到用户ID的映射
	userToConn map[string]*Conn       // 用户ID到连接的映射

	upgrader *websocket.Upgrader // WebSocket升级器
	logx.Logger
}

// NewServer 创建一个新的WebSocket服务器实例
func NewServer(addr string, opts ...ServerOptions) *Server {
	opt := NewServerOption(opts...)

	return &Server{
		routes:  make(map[string]HandlerFunc),
		addr:    addr,
		opt:     &opt,
		pattern: opt.pattern,
		upgrader: &websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		authentication: opt.Authentication,
		connToUser:     make(map[*Conn]string),
		userToConn:     make(map[string]*Conn),
		Logger:         logx.WithContext(context.Background()),
		TaskRunner:     threading.NewTaskRunner(opt.concurrency),
	}
}

// ServerWs 处理WebSocket连接请求
func (s *Server) ServerWs(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if r := recover(); r != nil {
			s.Errorf("server handler ws recover panic: %v", r)
		}
	}()

	//// 将HTTP连接升级为WebSocket连接
	//conn, err := s.upgrader.Upgrade(w, r, nil)
	//if err != nil {
	//	s.Errorf("upgrade websocket error: %v", err)
	//	return
	//}

	conn := NewConn(s, w, r)
	if conn == nil {
		return
	}

	// 对连接进行鉴权
	if !s.authentication.Auth(w, r) {
		s.Errorf("authentication failed")
		s.Send(&Message{
			FrameType: FrameData,
			Data:      []byte("不具备访问权限"),
		}, conn)
		conn.Close()
		return
	}

	// 添加连接，会有并发问题
	s.addConn(conn, r)

	// 根据连接对象获取请求信息
	go s.handlerConn(conn)
}

// 添加连接和用户ID的映射
func (s *Server) addConn(conn *Conn, req *http.Request) {
	uid := s.authentication.UserId(req)
	s.RWMutex.Lock()
	defer s.RWMutex.Unlock()

	// 验证用户是否已登录
	if c := s.userToConn[uid]; c != nil {
		// 已经存在连接，关闭旧连接
		c.Close()
	}

	s.connToUser[conn] = uid
	s.userToConn[uid] = conn
}

// CloseConn 关闭连接并删除映射
func (s *Server) CloseConn(conn *Conn) {
	s.RWMutex.Lock()
	defer s.RWMutex.Unlock()

	uid := s.connToUser[conn]
	if uid == "" {
		// 已经被关闭
		return
	}

	delete(s.connToUser, conn)
	delete(s.userToConn, uid)

	// 关闭连接
	conn.Close()
}

// 根据连接对象进行任务处理
func (s *Server) handlerConn(conn *Conn) {
	// 获取用户ID并赋值给连接对象
	uids := s.GetUsers(conn)
	conn.Uid = uids[0]

	// 处理任务
	go s.handlerWrite(conn)

	if s.isAck(nil) {
		go s.readAck(conn)
	}

	for {
		// 读取消息
		_, msg, err := conn.ReadMessage()
		if err != nil {
			s.Errorf("read message error: %v", err)
			s.CloseConn(conn)
			return
		}

		// 解析消息
		var message Message
		if err = json.Unmarshal(msg, &message); err != nil {
			s.Errorf("unmarshal message error: %v, msg: %v", err, string(msg))
			//s.CloseConn(conn)
			//return
			continue
		}

		if s.isAck(&message) {
			// 处理ack确认逻辑
			s.Info("conn message read ack msg %v", message)
			conn.appendMsgMq(&message)
		} else {
			// 不需要ack确认，直接发送到处理协程
			conn.message <- &message
		}
	}
}

// 判断消息是否为ack
func (s *Server) isAck(msg *Message) bool {
	if msg == nil {
		return s.opt.ack != NoAck
	}
	return s.opt.ack != NoAck && msg.FrameType != FrameNoAck
}

// ack处理
func (s *Server) readAck(conn *Conn) {

	send := func(msg *Message, conn *Conn) error {
		// 发送消息
		err := s.Send(msg, conn)
		if err == nil {
			return nil
		}

		// 发送失败，记录错误次数
		s.Errorf("message cak OnlyAck resend mid %v, seq %v", msg.Id, msg.AckSeq)
		conn.readMessage[0].errCount++
		conn.msgMu.Unlock()

		tempDelay := time.Duration(200*conn.readMessage[0].errCount) * time.Microsecond
		if max := 1 * time.Second; tempDelay > max {
			tempDelay = max
		}
		time.Sleep(tempDelay)

		return err
	}

	for {
		select {
		case <-conn.done: // 连接关闭，退出协程
			s.Infof("close message uid %v ", conn.Uid)
			return
		default:
		}
		// 从队列中读取新的消息
		conn.msgMu.Lock()
		if len(conn.readMessage) == 0 {
			// 没有消息，继续等待
			conn.msgMu.Unlock()
			// 增加睡眠
			time.Sleep(100 * time.Millisecond)
			continue
		}

		// 取出第一条消息
		msg := conn.readMessage[0]
		if msg.errCount > s.opt.sendErrCount {
			// 超过最大重试次数，移除消息
			s.Infof("conn send fail, message %v, ackType %v, maxSendErrCount %v", msg, s.opt.ack.ToString(), s.opt.sendErrCount)
			conn.msgMu.Unlock()

			delete(conn.readMessageSeq, msg.Id)
			conn.readMessage = conn.readMessage[1:]
			continue
		}

		// 判断ack的方式
		switch s.opt.ack {
		case OnlyAck: // 单次确认
			// 直接给客户端发送ack
			if err := send(&Message{
				FrameType: FrameAck,
				Id:        msg.Id,
				AckSeq:    msg.AckSeq + 1,
			}, conn); err != nil {
				// 发送失败，稍后重试
				continue
			}
			// 进行业务处理
			// 已经完成ack的确认，将消息从队列中移除
			conn.readMessage = conn.readMessage[1:]
			conn.msgMu.Unlock()

			conn.message <- msg
		case RigorAck: // 严格确认
			// 先回
			if msg.AckSeq == 0 {
				// 还没有ack确认，发送ack
				conn.readMessage[0].AckSeq++
				conn.readMessage[0].ackTime = time.Now()
				if err := send(&Message{
					FrameType: FrameAck,
					Id:        msg.Id,
					AckSeq:    msg.AckSeq,
				}, conn); err != nil {
					// 发送失败，稍后重试
					continue
				}
				s.Infof("message rigorAck send mid %v, seq %v, time %v", msg.Id, msg.AckSeq, msg.ackTime)
				conn.msgMu.Unlock()
				continue
			}

			// 再验证
			// 1. 客户端返回结果，再一次确认
			// 得到客户端的序号
			msgSeq := conn.readMessageSeq[msg.Id]
			if msgSeq.AckSeq > msg.AckSeq {
				// 客户端已经确认，进行业务处理
				conn.readMessage = conn.readMessage[1:]
				conn.msgMu.Unlock()

				conn.message <- msg
				s.Infof("message rigorAck success mid %v", msg.Id)
				continue
			}

			// 2. 客户端没有确认，考虑是不是超过了ack的确认时间
			val := s.opt.ackTimeout - time.Since(msg.ackTime)
			if !msg.ackTime.IsZero() && val <= 0 {
				// 2.2. 超过，结束确认
				delete(conn.readMessageSeq, msg.Id)
				conn.readMessage = conn.readMessage[1:]
				conn.msgMu.Unlock()
				continue
			}
			// 2.1. 未超过，重新发送
			conn.msgMu.Unlock()
			if err := send(&Message{
				FrameType: FrameAck,
				Id:        msg.Id,
				AckSeq:    msg.AckSeq,
			}, conn); err != nil {
				// 发送失败，稍后重试
				continue
			}
			s.Infof("message rigorAck resend mid %v, seq %v", msg.Id, msg.AckSeq)
			time.Sleep(3 * time.Second)
		}
	}
}

// 任务的处理
func (s *Server) handlerWrite(conn *Conn) {
	for {
		select {
		case <-conn.done: // 连接关闭，退出协程
			return
		case msg := <-conn.message:
			// 根据消息进行处理
			switch msg.FrameType {
			case FramePing:
				// 处理心跳包
				s.Send(&Message{FrameType: FramePing}, conn)
			case FrameData, FrameNoAck:
				// 根据请求method分发路由并执行
				if handler, ok := s.routes[msg.Method]; ok {
					handler(s, conn, msg)
				} else {
					s.Send(&Message{
						FrameType: FrameData,
						Data:      []byte(fmt.Sprintf("不存在执行的方法: %s", msg.Method)),
					}, conn)
				}
			}

			if s.isAck(msg) {
				conn.msgMu.Lock()
				delete(conn.readMessageSeq, msg.Id)
				conn.msgMu.Unlock()
			}
		}
	}
}

// GetConn 获取用户对应的连接
func (s *Server) GetConn(uids ...string) []*Conn {
	s.RWMutex.RLock()
	defer s.RWMutex.RUnlock()

	var conns []*Conn
	for _, uid := range uids {
		if conn, ok := s.userToConn[uid]; ok {
			conns = append(conns, conn)
		}
	}
	return conns
}

// GetUsers 获取用户ID列表，传入连接则获取指定连接的用户ID，否则获取全部用户ID
func (s *Server) GetUsers(conns ...*Conn) []string {
	s.RWMutex.RLock()
	defer s.RWMutex.RUnlock()

	var res []string
	if len(conns) == 0 {
		// 获取全部
		res = make([]string, 0, len(s.connToUser))
		for _, uid := range s.connToUser {
			res = append(res, uid)
		}
	} else {
		// 获取指定连接的用户ID
		for _, conn := range conns {
			if uid, ok := s.connToUser[conn]; ok {
				res = append(res, uid)
			}
		}
	}
	return res
}

// AddRoutes 添加路由
func (s *Server) AddRoutes(rs []Route) {
	for _, r := range rs {
		s.routes[r.Method] = r.Handler
	}
}

// SendByUid 发送消息到指定用户ID
func (s *Server) SendByUid(msg interface{}, uids ...string) error {
	if len(uids) == 0 {
		return fmt.Errorf("没有指定用户ID")
	}
	return s.Send(msg, s.GetConn(uids...)...)
}

// Send 发送消息到指定连接
func (s *Server) Send(msg interface{}, conns ...*Conn) error {
	if len(conns) == 0 {
		return fmt.Errorf("没有指定连接对象")
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("消息序列化失败: %v", err)
	}
	for _, conn := range conns {
		if err = conn.WriteMessage(websocket.TextMessage, data); err != nil {
			s.Errorf("发送消息失败: %v", err)
		}
	}
	return nil
}

// Start 启动服务
func (s *Server) Start() {
	http.HandleFunc(s.pattern, s.ServerWs)
	s.Info(http.ListenAndServe(s.addr, nil))
}

// Stop 停止服务
func (s *Server) Stop() {
	fmt.Println("停止服务")
}
