package svc

import (
	"my_IMSystem/apps/user/models"
	"my_IMSystem/apps/user/rpc/internal/config"
	"my_IMSystem/pkg/constants"
	"my_IMSystem/pkg/ctxdata"
	"my_IMSystem/pkg/wuid"
	"time"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config config.Config
	*redis.Redis
	UserModels models.UsersModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	err := wuid.Init(c.StartTime, c.MachineID)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config:     c,
		Redis:      redis.MustNewRedis(c.Redisx),
		UserModels: models.NewUsersModel(sqlx.NewMysql(c.Mysql.DataSource), c.Cache),
	}
}

// SetRootToken 设置系统用户的jwt token到redis中
func (svc *ServiceContext) SetRootToken() error {
	// 生成jwt Token
	systemToken, err := ctxdata.GenJwtToken(svc.Config.Jwt.AccessSecret, time.Now().Unix(), 999999999, constants.SYSTEM_ROOT_UID)
	if err != nil {
		return err
	}
	// 写入redis
	return svc.Redis.Set(constants.REDIS_SYSTEM_ROOT_TOKEN, systemToken)
}
