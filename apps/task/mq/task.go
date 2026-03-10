package main

import (
	"flag"
	"fmt"
	"log"
	"my_IMSystem/apps/task/mq/internal/config"
	"my_IMSystem/apps/task/mq/internal/handler"
	"my_IMSystem/apps/task/mq/internal/svc"
	"my_IMSystem/pkg/configserver"
	"sync"

	"github.com/zeromicro/go-zero/core/service"
)

var configFile = flag.String("f", "etc/dev/task.yaml", "the config file")

var wg sync.WaitGroup

func main() {
	flag.Parse()

	// 加载配置文件
	var c config.Config
	//conf.MustLoad(*configFile, &c)
	err := configserver.NewConfigServer(*configFile, configserver.NewSail(&configserver.Config{
		ETCDEndpoints:  "8.138.230.142:3379",
		ProjectKey:     "98c6f2c2287f4c73cea3d40ae7ec3ff2",
		Namespace:      "task",
		Configs:        "task-mq.yaml",
		ConfigFilePath: "/task/conf",
		LogLevel:       "DEBUG",
	})).MustLoad(&c, func(bytes []byte) error {
		var c config.Config
		err := configserver.LoadFromJsonBytes(bytes, &c)
		if err != nil {
			log.Println("load config err:", err)
			return err
		}
		log.Println("load config success, config info:", c)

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
	listen := handler.NewListen(ctx)

	// 创建服务组，用于统一管理和启动服务
	serviceGroup := service.NewServiceGroup()

	// 将所以服务添加到服务组中
	for _, s := range listen.Services() {
		// 注册服务
		serviceGroup.Add(s)
	}

	// 启动服务组，开始监听和处理请求
	fmt.Println("Starting mqueue at ....")
	serviceGroup.Start()
}
