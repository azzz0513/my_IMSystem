package main

import (
	"context"
	"fmt"


	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// 设置客户端连接配置
	clientOptions := options.Client().
		ApplyURI("mongodb://root1:123456@localhost:27017/test?authSource=test"). // 用户名和密码
		SetMaxPoolSize(100).                                                     // 最大连接数
		SetMinPoolSize(10)                                                       // 最小连接数

	// 连接到MongoDB
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		panic(err)
	}
	fmt.Println("Connected to MongoDB!")

	// 断开连接
	err = client.Disconnect(context.TODO())
	if err != nil {
		panic(err)
	}
	fmt.Println("Connection to MongoDB closed.")
}
