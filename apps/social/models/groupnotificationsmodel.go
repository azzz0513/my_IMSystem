package models

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ GroupNotificationsModel = (*customGroupNotificationsModel)(nil)

type (
	// GroupNotificationsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGroupNotificationsModel.
	GroupNotificationsModel interface {
		groupNotificationsModel
	}

	customGroupNotificationsModel struct {
		*defaultGroupNotificationsModel
	}
)

// NewGroupNotificationsModel returns a model for the database table.
func NewGroupNotificationsModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) GroupNotificationsModel {
	return &customGroupNotificationsModel{
		defaultGroupNotificationsModel: newGroupNotificationsModel(conn, c, opts...),
	}
}
