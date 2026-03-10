package logic

import (
	"context"
	"database/sql"
	"my_IMSystem/apps/social/models"
	"my_IMSystem/pkg/constants"
	"my_IMSystem/pkg/xerr"
	"time"

	"my_IMSystem/apps/social/rpc/internal/svc"
	"my_IMSystem/apps/social/rpc/social"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var (
	ErrOutOfGroupPermission = xerr.NewErrMsg("无权限处理入群申请")
	ErrGroupRequestHandled  = xerr.NewErrMsg("入群申请已被处理")
	ErrGroupRequestRefused  = xerr.NewErrMsg("入群申请已被拒绝")
)

type GroupPutInHandleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGroupPutInHandleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupPutInHandleLogic {
	return &GroupPutInHandleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GroupPutInHandle 处理入群申请
func (l *GroupPutInHandleLogic) GroupPutInHandle(in *social.GroupPutInHandleRequest) (*social.GroupPutInHandleResponse, error) {
	// 获取入群申请记录
	groupReq, err := l.svcCtx.GroupRequestsModel.FindOne(l.ctx, uint64(in.GroupRequestId))
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找入群申请记录%v出错，错误信息：%v", in.GroupRequestId, err)
	}

	// 验证处理人是否是群主或管理员
	handler, err := l.svcCtx.GroupMembersModel.FindByGidAndUid(l.ctx, groupReq.GroupId, in.HandleUid)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找群组%v中用户%v成员信息出错，错误信息：%v", groupReq.GroupId, in.HandleUid, err)
	}
	if constants.RoleLevel(int(handler.RoleLevel)) == constants.MemberRoleLevel {
		return nil, errors.WithStack(ErrOutOfGroupPermission)
	}

	// 验证是否验证
	// 将int64 类型的整数强制转换为 constants.HandlerResult 类型
	switch constants.HandleResult(groupReq.HandleResult.Int64) {
	case constants.PassHandleResult:
		return nil, errors.WithStack(ErrGroupRequestHandled)
	case constants.RefuseHandleResult:
		return nil, errors.WithStack(ErrGroupRequestRefused)
	}

	groupReq.HandleResult.Int64 = int64(in.HandleResult)
	// 修改申请结果，通过建立群成员记录
	err = l.svcCtx.GroupRequestsModel.Trans(l.ctx, func(ctx context.Context, session sqlx.Session) error {
		if err := l.svcCtx.GroupRequestsModel.UpdateBySession(l.ctx, session, groupReq); err != nil {
			return errors.Wrapf(xerr.NewDBErr(), "更新入群申请记录%v出错，错误信息：%v", in.GroupRequestId, err)
		}
		if constants.HandleResult(in.HandleResult) != constants.PassHandleResult {
			return nil
		}

		// 通过，添加群成员记录
		groupMember := &models.GroupMembers{
			GroupId: groupReq.GroupId,
			UserId:  groupReq.ReqId,
			JoinTime: sql.NullTime{
				Time:  time.Now(),
				Valid: true,
			},
			JoinSource: sql.NullInt64{
				Int64: groupReq.JoinSource.Int64,
				Valid: true,
			},
			InviterUid: sql.NullString{
				String: groupReq.InviterUserId.String,
				Valid:  true,
			},
			OperatorUid: sql.NullString{
				String: in.HandleUid,
				Valid:  true,
			},
		}

		_, err := l.svcCtx.GroupMembersModel.InsertBySession(l.ctx, session, groupMember)
		if err != nil {
			return errors.Wrapf(xerr.NewDBErr(), "新增群成员记录出错，错误信息：%v", err)
		}
		return nil
	})

	if constants.HandleResult(groupReq.HandleResult.Int64) != constants.PassHandleResult {
		return &social.GroupPutInHandleResponse{}, nil
	}

	return &social.GroupPutInHandleResponse{
		GroupId: groupReq.GroupId,
	}, nil
}
