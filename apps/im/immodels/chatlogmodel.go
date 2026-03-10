package immodels

import (
	"context"

	"github.com/zeromicro/go-zero/core/stores/mon"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var _ ChatLogModel = (*customChatLogModel)(nil)

var DefaultChatLogLimit int64 = 100

type (
	// ChatLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customChatLogModel.
	ChatLogModel interface {
		chatLogModel
		ListBySendTime(ctx context.Context, conversationId string, startSendTime, endSendTime, limit int64) ([]*ChatLog, error)
		ListByMsgIds(ctx context.Context, msgIds []string) ([]*ChatLog, error)
		UpdateMarkRead(ctx context.Context, id bson.ObjectID, readRecords []byte) error
		FindByMsgId(ctx context.Context, msgId string) (*ChatLog, error)
	}

	customChatLogModel struct {
		*defaultChatLogModel
	}
)

// NewChatLogModel returns a model for the mongo.
func NewChatLogModel(url, db, collection string) ChatLogModel {
	conn := mon.MustNewModel(url, db, collection)
	// 创建唯一索引
	_, _ = conn.Collection.Indexes().CreateOne(context.Background(),
		mongo.IndexModel{
			Keys:    bson.D{{Key: "msgId", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	)
	return &customChatLogModel{
		defaultChatLogModel: newDefaultChatLogModel(conn),
	}
}

func MustChatLogModel(url, db string) ChatLogModel {
	return NewChatLogModel(url, db, "chat_log")
}

func (m *customChatLogModel) ListBySendTime(ctx context.Context, conversationId string, startSendTime, endSendTime, limit int64) ([]*ChatLog, error) {
	var data []*ChatLog

	// 创建构建器
	findOpts := options.Find()

	// 设置排序
	findOpts.SetSort(bson.M{
		"sendTime": -1,
	})

	if limit > 0 {
		// 如果传入的 limit 大于 0，则使用传入的 limit
		findOpts.SetLimit(limit)
	} else {
		// 否则使用默认的 limit
		findOpts.SetLimit(DefaultChatLogLimit)
	}

	// 构建查询过滤器
	filter := bson.M{
		"conversationId": conversationId,
	}

	// 根据 startSendTime 和 endSendTime 构建时间范围过滤器
	if endSendTime > 0 {
		filter["sendTime"] = bson.M{
			"$gt":  endSendTime,
			"$lte": startSendTime,
		}
	} else {
		filter["sendTime"] = bson.M{
			"$lt": startSendTime,
		}
	}
	// 执行查询
	err := m.conn.Find(ctx, &data, filter, findOpts)
	switch err {
	case nil:
		return data, nil
	case mon.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *customChatLogModel) ListByMsgIds(ctx context.Context, msgIds []string) ([]*ChatLog, error) {
	var data []*ChatLog

	ids := make([]bson.ObjectID, 0, len(msgIds))

	for _, id := range msgIds {
		oid, _ := bson.ObjectIDFromHex(id)
		ids = append(ids, oid)
	}

	filter := bson.M{
		"_id": bson.M{
			"$in": ids,
		},
	}
	err := m.conn.Find(ctx, &data, filter)
	switch err {
	case nil:
		return data, nil
	case mon.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *customChatLogModel) UpdateMarkRead(ctx context.Context, id bson.ObjectID, readRecords []byte) error {
	_, err := m.conn.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{
		"readRecords": readRecords,
	}})
	return err
}

func (m *customChatLogModel) FindByMsgId(ctx context.Context, msgId string) (*ChatLog, error) {
	var data ChatLog
	err := m.conn.FindOne(ctx, &data, bson.M{"msgId": msgId})
	switch err {
	case nil:
		return &data, nil
	case mon.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}
