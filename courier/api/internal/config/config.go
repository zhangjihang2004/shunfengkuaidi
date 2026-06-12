package config

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf

	Auth struct {
		AccessSecret string
		AccessExpire int64
	}

	CourierRpc  zrpc.RpcClientConf
	PickupRpc   zrpc.RpcClientConf
	DeliveryRpc zrpc.RpcClientConf
	CommonRpc   zrpc.RpcClientConf
	MessageRpc  zrpc.RpcClientConf
	StatRpc     zrpc.RpcClientConf
	FeedbackRpc zrpc.RpcClientConf

	Qiniu struct {
		AccessKey  string
		SecretKey  string
		Bucket     string
		Domain     string
		UploadHost string `json:",optional"`
	}
}
