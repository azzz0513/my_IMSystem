package main

import (
	"flag"
	"fmt"
	"my_IMSystem/apps/im/ws/internal/config"
	"my_IMSystem/apps/im/ws/internal/handler"
	"my_IMSystem/apps/im/ws/internal/svc"
	"my_IMSystem/apps/im/ws/websocket"
	"my_IMSystem/pkg/configserver"
	_ "net/http/pprof" // 开启pprof
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/proc"
)

var configFile = flag.String("f", "etc/dev/im.yaml", "the config file")

var wg sync.WaitGroup

func main() {
	flag.Parse()

	// 加载配置文件
	var c config.Config
	//conf.MustLoad(*configFile, &c)
	err := configserver.NewConfigServer(*configFile, configserver.NewSail(&configserver.Config{
		ETCDEndpoints:  "8.138.230.142:3379",
		ProjectKey:     "98c6f2c2287f4c73cea3d40ae7ec3ff2",
		Namespace:      "im",
		Configs:        "im-ws.yaml",
		ConfigFilePath: "/im/conf",
		LogLevel:       "DEBUG",
	})).MustLoad(&c, func(bytes []byte) error {
		var c config.Config
		configserver.LoadFromJsonBytes(bytes, &c)

		// 停止服务对请求的接收
		proc.WrapUp()

		// 重启服务
		wg.Add(1)
		go func(c config.Config) {
			defer wg.Done()
			Run(c)
		}(c)
		return nil
	})
	if err != nil {
		panic(err)
	}

	// 启动服务
	wg.Add(1)
	go func(c config.Config) {
		defer wg.Done()
		Run(c)
	}(c)

	wg.Wait()
}

func Run(c config.Config) {
	// 初始化配置
	if err := c.SetUp(); err != nil {
		panic(err)
	}
	// 创建服务上下文
	ctx := svc.NewServiceContext(c)

	// 创建websocket服务
	srv := websocket.NewServer(c.ListenOn,
		websocket.WithServerAuthentication(handler.NewJwtAuth(ctx)),
		websocket.WithServerAck(websocket.OnlyAck),
		websocket.WithMaxConnectionIdle(24*7*time.Hour),
	)
	defer srv.Stop()

	// 注册处理器
	handler.RegisterHandlers(srv, ctx)

	// 启动服务
	fmt.Printf("Starting websocket server at %s...\n", c.ListenOn)
	srv.Start()
}
