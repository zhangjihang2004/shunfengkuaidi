package svc

import (
	"demo/cabinet-api/internal/config"
	"demo/cabinet-api/internal/middleware"
	"demo/cabinet-rpc/cabinet"
	"demo/package-rpc/pb"
	"demo/user-rpc/user"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config         config.Config
	AuthMiddleware rest.Middleware
	UserClient     user.User
	CabinetClient  cabinet.Cabinet
	PackageClient  pb.Package
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:         c,
		AuthMiddleware: middleware.NewAuthMiddleware().Handle,
		UserClient:     user.NewUser(zrpc.MustNewClient(c.UserRpc)),
		CabinetClient:  cabinet.NewCabinet(zrpc.MustNewClient(c.CabinetRpc)),
		PackageClient:  pb.NewPackage(zrpc.MustNewClient(c.PackageRpc)),
	}
}
