package config

import (
	"github.com/zeromicro/go-zero/zrpc"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type Config struct {
	zrpc.RpcServerConf
	DataSource string
	Redis      redis.RedisConf
	CabinetRpc zrpc.RpcClientConf
}
