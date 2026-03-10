// test/benchmark/ws_bench.go
package main

import (
    "flag"
    "fmt"
    "log"
    "net/http"
    "sync"
    "sync/atomic"
    "time"

    "github.com/gorilla/websocket"
)

var (
    concurrency = flag.Int("c", 1000, "并发连接数")
    addr        = flag.String("addr", "ws://127.0.0.1:10090/ws", "WebSocket服务地址")
    token       = flag.String("token", "YOUR_JWT_TOKEN", "用于认证的Token (模拟场景可能需要跳过鉴权或生成多Token)")
)

func main() {
    flag.Parse()

    var connected int64
    var failed int64
    var wg sync.WaitGroup

    log.Printf("开始压测: 目标=%s, 并发=%d", *addr, *concurrency)

    for i := 0; i < *concurrency; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            
            // 可以在这里添加 Header 鉴权
            header := http.Header{}
            header.Add("Sec-WebSocket-Protocol", *token) 

            conn, _, err := websocket.DefaultDialer.Dial(*addr, header)
            if err != nil {
                atomic.AddInt64(&failed, 1)
                // log.Printf("连接失败: %v", err) // 错误太多时注释掉
                return
            }
            defer conn.Close()

            atomic.AddInt64(&connected, 1)

            // 模拟心跳维持连接
            ticker := time.NewTicker(time.Second * 30)
            defer ticker.Stop()

            for {
                select {
                case <-ticker.C:
                    // 发送心跳或其他简单消息
                    err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type": 0}`)) // 假设 0 是心跳
                    if err != nil {
                        return
                    }
                }
            }
        }(i)
        
        // 避免瞬间发起所有连接导致本地端口耗尽，稍微休眠
        if i%100 == 0 {
            time.Sleep(time.Millisecond * 100)
            fmt.Printf("\r已发起连接: %d, 成功: %d, 失败: %d", i, atomic.LoadInt64(&connected), atomic.LoadInt64(&failed))
        }
    }

    wg.Wait()
    log.Printf("\n压测结束. 最终在线: %d", atomic.LoadInt64(&connected))
}