package group

import (
	"context"
	"my_IMSystem/apps/social/rpc/social"
	"my_IMSystem/pkg/ctxdata"

	"my_IMSystem/apps/social/api/internal/svc"
	"my_IMSystem/apps/social/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GroupListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户申群列表
func NewGroupListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupListLogic {
	return &GroupListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GroupListLogic) GroupList(req *types.GroupListRep) (resp *types.GroupListResp, err error) {
	// 获取用户ID
	uid := ctxdata.GetUid(l.ctx)

	respList, err := l.svcCtx.Social.GroupList(l.ctx, &social.GroupListRequest{
		UserId: uid,
	})
	if err != nil {
		return nil, err
	}

	// 拼装返回数据
	List := make([]*types.Groups, 0, len(respList.List))
	for _, group := range respList.List {
		List = append(List, &types.Groups{
			Id:        group.Id,
			Name:      group.Name,
			Icon:      group.Icon,
			GroupType: int64(group.GroupType),
			Status:    int64(group.Status),
		})
	}

	resp = &types.GroupListResp{
		List: List,
	}

	return
}
