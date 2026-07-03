package svc

import (
	"demo/cabinet-rpc/cabinet"
	"demo/model"
	"demo/package-rpc/internal/config"
	"database/sql"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
	_ "github.com/go-sql-driver/mysql"
)

type ServiceContext struct {
	Config        config.Config
	PackageModel  *model.PackageModel
	RedisClient   *redis.Redis
	CabinetClient cabinet.Cabinet
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := sql.Open("mysql", c.DataSource)
	if err != nil {
		panic(err)
	}
	return &ServiceContext{
		Config:        c,
		PackageModel:  model.NewPackageModel(db),
		RedisClient:   redis.MustNewRedis(c.Redis),
		CabinetClient: cabinet.NewCabinet(zrpc.MustNewClient(c.CabinetRpc)),
	}
}
