package svc

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/config"
	"sfexpress/courier/thirdparty/amap"
)

type ServiceContext struct {
	Config                config.Config
	SqlConn               sqlx.SqlConn
	Redis                 *redis.Redis
	CourierModel          model.CourierModel
	OrderModel            model.OrderModel
	DeliveryTrackingModel model.DeliveryTrackingModel
	CourierLocationModel  model.CourierLocationModel
	MessageModel          model.MessageModel
	FeedbackModel         model.FeedbackModel
	AmapClient            *amap.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Mysql.DataSource)
	// 用 NewRedis（懒连接）替代 MustNewRedis（启动期强校验），
	// 让 Redis 没起的时候服务依然能启动，等真正访问时再连。
	rds, err := redis.NewRedis(redis.RedisConf{
		Host: c.CacheRedis[0].Host,
		Type: c.CacheRedis[0].Type,
		Pass: c.CacheRedis[0].Pass,
	})
	if err != nil {
		// 退一步：本机调试时 Redis 不可用，也不阻止服务起来
		rds = nil
	}
	return &ServiceContext{
		Config:                c,
		SqlConn:               conn,
		Redis:                 rds,
		CourierModel:          model.NewCourierModel(conn, c.CacheRedis),
		OrderModel:            model.NewOrderModel(conn, c.CacheRedis),
		DeliveryTrackingModel: model.NewDeliveryTrackingModel(conn, c.CacheRedis),
		CourierLocationModel:  model.NewCourierLocationModel(conn, c.CacheRedis),
		MessageModel:          model.NewMessageModel(conn, c.CacheRedis),
		FeedbackModel:         model.NewFeedbackModel(conn, c.CacheRedis),
		AmapClient:            amap.NewClient(c.Amap.ApiKey),
	}
}
