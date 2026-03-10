package msgTransfer

import (
	"my_IMSystem/apps/im/ws/ws"
	"my_IMSystem/pkg/constants"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type groupMsgRead struct {
	mu sync.Mutex

	ConversationId string

	push   *ws.Push
	pushCh chan *ws.Push
	count  int
	// 上次推送时间
	pushTime time.Time
	done     chan struct{}
}

func newGroupMsgRead(push *ws.Push, pushCh chan *ws.Push) *groupMsgRead {
	m := &groupMsgRead{
		ConversationId: push.ConversationId,
		push:           push,
		pushCh:         pushCh,
		count:          1,
		pushTime:       time.Now(),
		done:           make(chan struct{}),
	}

	go m.transfer()

	return m
}

// merge 合并消息已读记录
func (m *groupMsgRead) mergePush(push *ws.Push) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.count++
	for msgId, read := range push.ReadRecords {
		m.push.ReadRecords[msgId] = read
	}
}

// transfer 传输已读消息记录
func (m *groupMsgRead) transfer() {
	timer := time.NewTimer(GroupMsgReadRecordDelayTime / 2)
	defer timer.Stop()

	for {
		select {
		case <-m.done:
			return
		case <-timer.C:
			// 超时发送
			m.mu.Lock()

			pushTime := m.pushTime
			val := GroupMsgReadRecordDelayTime - time.Since(pushTime)
			push := m.push

			if val > 0 && m.count < GroupMsgReadRecordDelayCount || push == nil {
				if val > 0 {
					timer.Reset(val)
				}
				// 未到达发送条件，继续等待
				m.mu.Unlock()
				continue
			}

			m.pushTime = time.Now()
			m.push = nil
			m.count = 0
			m.mu.Unlock()
			timer.Reset(GroupMsgReadRecordDelayTime / 2)
			m.mu.Unlock()

			logx.Infof("超过合并的条件，推送群已读消息：%v", push)
			m.pushCh <- push
		default:
			// 超量发送
			m.mu.Lock()

			if m.count >= GroupMsgReadRecordDelayCount {
				push := m.push
				m.push = nil
				m.count = 0
				m.mu.Unlock()

				// 推送消息
				logx.Infof("default 超过合并的条件，推送群已读消息：%v", push)
				m.pushCh <- push
				continue
			}

			if m.isIdle() {
				// 空闲，清理
				m.mu.Unlock()
				// 使用msgReadTransfer释放
				m.pushCh <- &ws.Push{
					ChatType:       constants.GroupChat,
					ConversationId: m.ConversationId,
				}
				continue
			}

			m.mu.Unlock()
			tempDelay := GroupMsgReadRecordDelayTime / 4
			if tempDelay > time.Second {
				tempDelay = time.Second
			}
			time.Sleep(tempDelay)
		}
	}
}

// IsIdle 判断是否空闲
func (m *groupMsgRead) IsIdle() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.isIdle()
}

// isIdle 判断是否空闲
func (m *groupMsgRead) isIdle() bool {
	pushTime := m.pushTime
	val := GroupMsgReadRecordDelayTime*2 - time.Since(pushTime)

	if val <= 0 && m.push == nil && m.count == 0 {
		return true
	}
	return false
}

// clear 清理资源
func (m *groupMsgRead) clear() {
	select {
	case <-m.done:
	default:
		close(m.done)
	}

	m.push = nil
}
