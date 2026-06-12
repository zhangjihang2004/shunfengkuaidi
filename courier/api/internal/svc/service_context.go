package svc

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"

	"sfexpress/courier/api/internal/config"
	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/rpc/commonclient"
	"sfexpress/courier/rpc/courierclient"
	"sfexpress/courier/rpc/deliveryclient"
	"sfexpress/courier/rpc/messageclient"
	"sfexpress/courier/rpc/pickupclient"
	"sfexpress/courier/rpc/statclient"
	"sfexpress/courier/rpc/feedbackclient"
	"sfexpress/courier/thirdparty/qiniu"
)

type ServiceContext struct {
	Config      config.Config
	CourierRpc  courierclient.Courier
	PickupRpc   pickupclient.Pickup
	DeliveryRpc deliveryclient.Delivery
	CommonRpc   commonclient.Common
	MessageRpc  messageclient.Message
	StatRpc     statclient.Stat
	FeedbackRpc feedbackclient.Feedback
	QiniuCli    *qiniu.Client
	CourierAuth rest.Middleware
	Cors        rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:      c,
		CourierRpc:  courierclient.NewCourier(zrpc.MustNewClient(c.CourierRpc)),
		PickupRpc:   pickupclient.NewPickup(zrpc.MustNewClient(c.PickupRpc)),
		DeliveryRpc: deliveryclient.NewDelivery(zrpc.MustNewClient(c.DeliveryRpc)),
		CommonRpc:   commonclient.NewCommon(zrpc.MustNewClient(c.CommonRpc)),
		MessageRpc:  messageclient.NewMessage(zrpc.MustNewClient(c.MessageRpc)),
		StatRpc:     statclient.NewStat(zrpc.MustNewClient(c.StatRpc)),
		FeedbackRpc: feedbackclient.NewFeedback(zrpc.MustNewClient(c.FeedbackRpc)),
		QiniuCli:    qiniu.NewClientWithHost(c.Qiniu.AccessKey, c.Qiniu.SecretKey, c.Qiniu.Bucket, c.Qiniu.Domain, c.Qiniu.UploadHost),
		CourierAuth: middleware.NewCourierAuthMiddleware().Handle,
		Cors:        middleware.NewCorsMiddleware().Handle,
	}
}
