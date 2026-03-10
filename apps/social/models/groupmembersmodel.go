package models

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ GroupMembersModel = (*customGroupMembersModel)(nil)

type (
	// GroupMembersModel is an interface to be customized, add more methods here,
	// and implement the added methods in customGroupMembersModel.
	GroupMembersModel interface {
		groupMembersModel
		ListByUid(ctx context.Context, uid string) ([]string, error)
		ListByGid(ctx context.Context, gid string) ([]*GroupMembers, error)
		FindByGidAndUid(ctx context.Context, gid string, uid string) (*GroupMembers, error)
		InsertBySession(ctx context.Context, session sqlx.Session, data *GroupMembers) (sql.Result, error)
	}

	customGroupMembersModel struct {
		*defaultGroupMembersModel
	}
)

// NewGroupMembersModel returns a model for the database table.
func NewGroupMembersModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) GroupMembersModel {
	return &customGroupMembersModel{
		defaultGroupMembersModel: newGroupMembersModel(conn, c, opts...),
	}
}

func (m *defaultGroupMembersModel) ListByUid(ctx context.Context, uid string) ([]string, error) {
	query := fmt.Sprintf("select group_id from %s where `user_id` = ?", m.table)

	var resp []string
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, uid)
	switch err {
	case nil:
		return resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultGroupMembersModel) ListByGid(ctx context.Context, gid string) ([]*GroupMembers, error) {
	query := fmt.Sprintf("select * from %s where `group_id` = ?", m.table)

	var resp []*GroupMembers
	err := m.QueryRowsNoCacheCtx(ctx, &resp, query, gid)
	switch err {
	case nil:
		return resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultGroupMembersModel) FindByGidAndUid(ctx context.Context, gid string, uid string) (*GroupMembers, error) {
	query := fmt.Sprintf("select %s from %s where `group_id` = ? and `user_id` = ?", groupMembersRows, m.table)

	var resp *GroupMembers
	err := m.QueryRowNoCacheCtx(ctx, &resp, query, gid, uid)
	switch err {
	case nil:
		return resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultGroupMembersModel) InsertBySession(ctx context.Context, session sqlx.Session, data *GroupMembers) (sql.Result, error) {
	groupMembersIdKey := fmt.Sprintf("%s%v", cacheGroupMembersIdPrefix, data.Id)
	ret, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("insert into %s (%s) values (?, ?, ?, ?, ?, ?, ?)", m.table, groupMembersRowsExpectAutoSet)
		return session.ExecCtx(ctx, query, data.GroupId, data.UserId, data.RoleLevel, data.JoinTime, data.JoinSource, data.InviterUid, data.OperatorUid)
	}, groupMembersIdKey)
	return ret, err
}
