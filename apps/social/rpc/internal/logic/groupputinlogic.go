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
)

var (
	ErrGroupNotFound    = xerr.NewErrMsg("群组不存在")
	ErrMemberExist      = xerr.NewErrMsg("用户已是群成员")
	ErrInviterNotMember = xerr.NewErrMsg("邀请人不是群成员")
)

type GroupPutInLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGroupPutInLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupPutInLogic {
	return &GroupPutInLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GroupPutIn 申请加入群组
func (l *GroupPutInLogic) GroupPutIn(in *social.GroupPutInRequest) (*social.GroupPutInResponse, error) {
	// 查看群组是否存在
	_, err := l.svcCtx.GroupsModel.FindOne(l.ctx, in.GroupId)
	if err != nil {
		if err == models.ErrNotFound {
			return nil, errors.WithStack(ErrGroupNotFound)
		}
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找群组%v信息出错，错误信息：%v", in.GroupId, err)
	}
	// 当前用户是否已经是群成员
	_, err = l.svcCtx.GroupMembersModel.FindByGidAndUid(l.ctx, in.GroupId, in.ReqId)
	if err == nil {
		return nil, errors.WithStack(ErrMemberExist)
	}
	if err != models.ErrNotFound {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找用户%v在群组%v中成员信息出错，错误信息：%v", in.ReqId, in.GroupId, err)
	}

	// 查看是否有未处理的入群申请记录
	groupReq, err := l.svcCtx.GroupRequestsModel.FindByReqIdAndGid(l.ctx, in.ReqId, in.GroupId)
	if err != nil && err != models.ErrNotFound {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找用户%v对群组%v的入群申请记录出错，错误信息：%v", in.ReqId, in.GroupId, err)
	}
	if groupReq != nil {
		// 已有未处理的申请记录，直接返回
		return &social.GroupPutInResponse{
			GroupId: groupReq.GroupId,
		}, nil
	}

	// 根据情况创建入群申请记录
	handleResult := int(constants.NoHandleResult)
	switch constants.JoinSource(int(in.GetJoinSource())) {
	case constants.SearchJoinSource:
		// 搜索加入，需要管理员审批，创建申请记录
		// 无需特别处理
	case constants.FriendInviteJoinSource:
		// 查看邀请人是否是群成员
		inviterMember, err := l.svcCtx.GroupMembersModel.FindByGidAndUid(l.ctx, in.GroupId, in.InviterUid)
		if err != nil {
			if err == models.ErrNotFound {
				return nil, errors.WithStack(ErrInviterNotMember)
			}
			return nil, errors.Wrapf(xerr.NewDBErr(), "查找群组%v中邀请人%v成员信息出错，错误信息：%v", in.GroupId, in.InviterUid, err)
		}
		// 邀请人的角色级别
		inviterRoleLevel := constants.RoleLevel(int(inviterMember.RoleLevel))
		if inviterRoleLevel == constants.MemberRoleLevel {
			// 普通成员邀请，需管理员审批，创建申请记录
			// 无需特别处理
		} else {
			// 群主或管理员邀请，直接通过
			handleResult = int(constants.PassHandleResult)
		}
	case constants.GroupShareJoinSource:
		// 群分享加入，需要管理员审批，创建申请记录
		// 无需特别处理
	default:
		return nil, errors.Wrapf(xerr.NewErrMsg("未知的入群来源"), "用户%v对群组%v的入群申请，未知的入群来源：%v", in.ReqId, in.GroupId, in.GetJoinSource())
	}

	// 添加入群申请记录
	req := &models.GroupRequests{
		ReqId:   in.ReqId,
		GroupId: in.GroupId,
		ReqMsg: sql.NullString{
			String: in.ReqMsg,
			Valid:  true,
		},
		ReqTime: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		JoinSource: sql.NullInt64{
			Int64: int64(in.JoinSource),
			Valid: true,
		},
		InviterUserId: sql.NullString{
			String: in.InviterUid,
			Valid:  true,
		},
		HandleResult: sql.NullInt64{
			Int64: int64(handleResult),
			Valid: true,
		},
	}
	_, err = l.svcCtx.GroupRequestsModel.Insert(l.ctx, req)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "新增用户%v对群组%v的入群申请记录出错，错误信息：%v", in.ReqId, in.GroupId, err)
	}
	return &social.GroupPutInResponse{}, nil
}
