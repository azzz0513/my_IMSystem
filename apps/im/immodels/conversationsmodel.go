package immodels

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/stores/mon"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var _ ConversationsModel = (*customConversationsModel)(nil)

type (
	// ConversationsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customConversationsModel.
	ConversationsModel interface {
		conversationsModel
		FindByUserId(ctx context.Context, uid string) (*Conversations, error)
		NewUpdate(ctx context.Context, data *Conversations) (*mongo.UpdateResult, error)
	}

	customConversationsModel struct {
		*defaultConversationsModel
	}
)

// NewConversationsModel returns a model for the mongo.
func NewConversationsModel(url, db, collection string) ConversationsModel {
	conn := mon.MustNewModel(url, db, collection)
	return &customConversationsModel{
		defaultConversationsModel: newDefaultConversationsModel(conn),
	}
}

func MustConversationsModel(url, db string) ConversationsModel {
	return NewConversationsModel(url, db, "conversations")
}

func (m *customConversationsModel) FindByUserId(ctx context.Context, uid string) (*Conversations, error) {
	var data Conversations

	err := m.conn.FindOne(ctx, &data, bson.M{
		"userId": uid,
	})
	switch err {
	case nil:
		return &data, nil
	case mon.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *customConversationsModel) NewUpdate(ctx context.Context, data *Conversations) (*mongo.UpdateResult, error) {
	data.UpdateAt = time.Now()
	// 配置upsert选项
	updateOpts := options.UpdateOne()
	// 如果设置为true，则在没有匹配的文档时会创建一个新文档，在有匹配的文档时则执行更新操作
	updateOpts.SetUpsert(true)
	// 执行更新操作
	res, err := m.conn.UpdateOne(ctx, bson.M{"_id": data.ID}, bson.M{"$set": data}, updateOpts)
	return res, err
}
