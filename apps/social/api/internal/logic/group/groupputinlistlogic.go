package group

import (
	"context"
	"my_IMSystem/apps/social/rpc/social"

	"my_IMSystem/apps/social/api/internal/svc"
	"my_IMSystem/apps/social/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GroupPutInListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 申请进群列表
func NewGroupPutInListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupPutInListLogic {
	return &GroupPutInListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GroupPutInListLogic) GroupPutInList(req *types.GroupPutInListRep) (resp *types.GroupPutInListResp, err error) {
	groupReqs, err := l.svcCtx.Social.GroupPutInList(l.ctx, &social.GroupPutInListRequest{
		GroupId: req.GroupId,
	})
	if err != nil {
		return nil, err
	}

	if len(groupReqs.List) == 0 {
		return &types.GroupPutInListResp{}, nil
	}

	// 拼装返回数据
	List := make([]*types.GroupRequests, 0, len(groupReqs.List))
	for _, req := range groupReqs.List {
		List = append(List, &types.GroupRequests{
			GroupId:       req.GroupId,
			UserId:        req.ReqId,
			ReqMsg:        req.ReqMsg,
			ReqTime:       req.ReqTime,
			HandleResult:  int64(req.HandleResult),
			JoinSource:    int64(req.JoinSource),
			InviterUserId: req.InviterUid,
		})
	}

	resp = &types.GroupPutInListResp{
		List: List,
	}
	return
}
