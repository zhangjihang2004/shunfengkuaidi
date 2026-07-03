package handler

import (
	"demo/cabinet-api/internal/svc"
	"github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes(
		[]rest.Route{
			{
				Method:  "POST",
				Path:    "/api/auth/register",
				Handler: RegisterHandler(svcCtx),
			},
			{
				Method:  "POST",
				Path:    "/api/auth/login",
				Handler: LoginHandler(svcCtx),
			},
		},
	)

	server.AddRoutes(
		[]rest.Route{
			{
				Method:  "GET",
				Path:    "/api/user/packages",
				Handler: svcCtx.AuthMiddleware(UserPackagesHandler(svcCtx)),
			},
			{
				Method:  "POST",
				Path:    "/api/user/pickup",
				Handler: svcCtx.AuthMiddleware(UserPickupHandler(svcCtx)),
			},
			{
				Method:  "GET",
				Path:    "/api/courier/cabinets",
				Handler: svcCtx.AuthMiddleware(CourierCabinetsHandler(svcCtx)),
			},
			{
				Method:  "GET",
				Path:    "/api/courier/cabinets/:id/boxes",
				Handler: svcCtx.AuthMiddleware(CourierBoxesHandler(svcCtx)),
			},
			{
				Method:  "POST",
				Path:    "/api/courier/dropoff",
				Handler: svcCtx.AuthMiddleware(CourierDropoffHandler(svcCtx)),
			},
			{
				Method:  "GET",
				Path:    "/api/courier/packages",
				Handler: svcCtx.AuthMiddleware(CourierPackagesHandler(svcCtx)),
			},
			{
				Method:  "POST",
				Path:    "/api/admin/cabinets",
				Handler: svcCtx.AuthMiddleware(AdminCreateCabinetHandler(svcCtx)),
			},
			{
				Method:  "GET",
				Path:    "/api/admin/cabinets",
				Handler: svcCtx.AuthMiddleware(AdminListCabinetsHandler(svcCtx)),
			},
			{
				Method:  "POST",
				Path:    "/api/admin/cabinets/:id/boxes",
				Handler: svcCtx.AuthMiddleware(AdminAddBoxesHandler(svcCtx)),
			},
			{
				Method:  "GET",
				Path:    "/api/admin/cabinets/:id/status",
				Handler: svcCtx.AuthMiddleware(AdminCabinetStatusHandler(svcCtx)),
			},
		},
	)
}
