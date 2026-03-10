package logic

import (
	"my_IMSystem/apps/user/rpc/internal/config"
	"my_IMSystem/apps/user/rpc/internal/svc"
	"path/filepath"

	"github.com/zeromicro/go-zero/core/conf"
)

var svcCtx *svc.ServiceContext

func init() {
	var c config.Config
	conf.MustLoad(filepath.Join("../../etc/user.yaml"), &c)
	svcCtx = svc.NewServiceContext(c)
}
