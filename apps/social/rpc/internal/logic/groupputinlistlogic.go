package logic

import (
	"context"
	"my_IMSystem/pkg/xerr"

	"my_IMSystem/apps/social/rpc/internal/svc"
	"my_IMSystem/apps/social/rpc/social"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
)

type GroupPutInListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGroupPutInListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupPutInListLogic {
	return &GroupPutInListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GroupPutInListLogic) GroupPutInList(in *social.GroupPutInListRequest) (*social.GroupPutInListResponse, error) {
	// 根据群ID查询加群申请列表
	groupRequests, err := l.svcCtx.GroupRequestsModel.ListByGid(l.ctx, in.GroupId)
	if err != nil {
		return nil, errors.Wrapf(xerr.NewDBErr(), "查找群%v的加群申请列表出错，错误信息：%v", in.GroupId, err)
	}

	if len(groupRequests) == 0 {
		return &social.GroupPutInListResponse{}, nil
	}

	// 拼装返回数据
	var respList []*social.GroupRequest
	for _, v := range groupRequests {
		respList = append(respList, &social.GroupRequest{
			GroupId:      v.GroupId,
			ReqId:        v.ReqId,
			ReqMsg:       v.ReqMsg.String,
			ReqTime:      v.ReqTime.Time.Unix(),
			HandleResult: int32(v.HandleResult.Int64),
			JoinSource:   int32(v.JoinSource.Int64),
			InviterUid:   v.InviterUserId.String,
		})
	}

	return &social.GroupPutInListResponse{
		List: respList,
	}, nil
}
