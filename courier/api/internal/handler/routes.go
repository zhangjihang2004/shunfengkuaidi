package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest"

	commonHandler "sfexpress/courier/api/internal/handler/common"
	courierHandler "sfexpress/courier/api/internal/handler/courier"
	deliveryHandler "sfexpress/courier/api/internal/handler/delivery"
	feedbackHandler "sfexpress/courier/api/internal/handler/feedback"
	healthHandler "sfexpress/courier/api/internal/handler/health"
	messageHandler "sfexpress/courier/api/internal/handler/message"
	pickupHandler "sfexpress/courier/api/internal/handler/pickup"
	statHandler "sfexpress/courier/api/internal/handler/stat"
	"sfexpress/courier/api/internal/svc"
)

func RegisterHandlers(server *rest.Server, svcCtx *svc.ServiceContext) {
	// 健康检查（公开）
	server.AddRoutes(
		[]rest.Route{
			{
				Method:  http.MethodGet,
				Path:    "/health",
				Handler: healthHandler.HealthHandler(),
			},
		},
	)

	// 公开接口：登录 + 发送验证码
	server.AddRoutes(
		[]rest.Route{
			{
				Method:  http.MethodPost,
				Path:    "/api/courier/login",
				Handler: courierHandler.LoginHandler(svcCtx),
			},
			{
				Method:  http.MethodPost,
				Path:    "/api/courier/sms/send",
				Handler: courierHandler.SendSmsCodeHandler(svcCtx),
			},
		},
	)

	// 鉴权接口
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{svcCtx.CourierAuth},
			[]rest.Route{
				{
					Method:  http.MethodGet,
					Path:    "/api/courier/info",
					Handler: courierHandler.InfoHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/courier/status",
					Handler: courierHandler.StatusHandler(svcCtx),
				},
			}...,
		),
		rest.WithJwt(svcCtx.Config.Auth.AccessSecret),
	)

	// 收件模块（鉴权）
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{svcCtx.CourierAuth},
			[]rest.Route{
				{
					Method:  http.MethodPost,
					Path:    "/api/pickup/create",
					Handler: pickupHandler.PickupCreateHandler(svcCtx),
				},
				{
					Method:  http.MethodGet,
					Path:    "/api/pickup/list",
					Handler: pickupHandler.PickupListHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/pickup/scan",
					Handler: pickupHandler.PickupScanHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/pickup/print",
					Handler: pickupHandler.PickupPrintHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/pickup/abnormal",
					Handler: pickupHandler.PickupAbnormalHandler(svcCtx),
				},
				{
					Method:  http.MethodGet,
					Path:    "/api/pickup/detail",
					Handler: pickupHandler.PickupDetailHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/pickup/sms",
					Handler: pickupHandler.PickupSmsHandler(svcCtx),
				},
			}...,
		),
		rest.WithJwt(svcCtx.Config.Auth.AccessSecret),
	)

	// 派送模块（鉴权）
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{svcCtx.CourierAuth},
			[]rest.Route{
				{
					Method:  http.MethodGet,
					Path:    "/api/delivery/list",
					Handler: deliveryHandler.DeliveryListHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/delivery/scan",
					Handler: deliveryHandler.DeliveryScanHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/delivery/complete",
					Handler: deliveryHandler.DeliveryCompleteHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/delivery/cabinet",
					Handler: deliveryHandler.DeliveryCabinetHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/delivery/abnormal",
					Handler: deliveryHandler.DeliveryAbnormalHandler(svcCtx),
				},
				{
					Method:  http.MethodGet,
					Path:    "/api/delivery/detail",
					Handler: deliveryHandler.DeliveryDetailHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/delivery/sms",
					Handler: deliveryHandler.DeliverySmsHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/delivery/route",
					Handler: deliveryHandler.DeliveryRouteHandler(svcCtx),
				},
			}...,
		),
		rest.WithJwt(svcCtx.Config.Auth.AccessSecret),
	)

	// 公共模块（鉴权）
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{svcCtx.CourierAuth},
			[]rest.Route{
				{
					Method:  http.MethodPost,
					Path:    "/api/common/scan",
					Handler: commonHandler.CommonScanHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/common/location",
					Handler: commonHandler.CommonLocationHandler(svcCtx),
				},
			}...,
		),
		rest.WithJwt(svcCtx.Config.Auth.AccessSecret),
	)

	// 消息模块（鉴权）
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{svcCtx.CourierAuth},
			[]rest.Route{
				{
					Method:  http.MethodGet,
					Path:    "/api/message/list",
					Handler: messageHandler.MessageListHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/message/read",
					Handler: messageHandler.MessageReadHandler(svcCtx),
				},
				{
					Method:  http.MethodPost,
					Path:    "/api/message/push",
					Handler: messageHandler.MessagePushHandler(svcCtx),
				},
			}...,
		),
		rest.WithJwt(svcCtx.Config.Auth.AccessSecret),
	)

	// 反馈模块（鉴权）
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{svcCtx.CourierAuth},
			[]rest.Route{
				{
					Method:  http.MethodPost,
					Path:    "/api/feedback",
					Handler: feedbackHandler.FeedbackCreateHandler(svcCtx),
				},
				{
					Method:  http.MethodGet,
					Path:    "/api/feedback/list",
					Handler: feedbackHandler.FeedbackListHandler(svcCtx),
				},
			}...,
		),
		rest.WithJwt(svcCtx.Config.Auth.AccessSecret),
	)

	// 统计模块（鉴权）
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{svcCtx.CourierAuth},
			[]rest.Route{
				{
					Method:  http.MethodGet,
					Path:    "/api/stat/today",
					Handler: statHandler.StatTodayHandler(svcCtx),
				},
				{
					Method:  http.MethodGet,
					Path:    "/api/stat/history",
					Handler: statHandler.StatHistoryHandler(svcCtx),
				},
			}...,
		),
		rest.WithJwt(svcCtx.Config.Auth.AccessSecret),
	)
}
