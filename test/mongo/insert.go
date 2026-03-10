package main

import (
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var client *mongo.Client

func main() {

}

func init() {
	// 设置客户端连接配置
	clientOptions := options.Client().
		ApplyURI("mongodb://root1:123456@localhost:27017/test?authSource=test").
		SetMaxPoolSize(100). // 最大连接数
		SetMinPoolSize(10)   // 最小连接数

	// 连接到MongoDB
	_client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		panic(err)
	}
	fmt.Println("Connected to MongoDB!")

	// 首次Ping，能更快暴露鉴权/网络问题
	if err := _client.Ping(context.TODO(), nil); err != nil {
		// 这里直接 panic 以便看到明确错误
		panic(fmt.Errorf("ping mongo failed: %w", err))
	}

	client = _client
	// 执行插入操作
	insert()
	// 断开连接
	err = client.Disconnect(context.TODO())
	if err != nil {
		panic(err)
	}
	fmt.Println("Connection to MongoDB closed.")
}

func insert() {
	collection := client.Database("test").Collection("users")
	// 定义要插入的文档
	document := bson.D{
		{"name", "Alice"},
		{"age", 30},
		{"email", "New York"},
	}
	// 插入文档
	insertResult, err := collection.InsertOne(context.Background(), document)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Inserted document ID:", insertResult.InsertedID)
}
