package main

import (
	"flag"
	"fmt"

	"demo/package-rpc/internal/config"
	"demo/package-rpc/internal/server"
	"demo/package-rpc/internal/svc"
	"demo/package-rpc/pb"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/package.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterPackageServer(grpcServer, server.NewPackageServer(ctx))
		reflection.Register(grpcServer)
	})
	defer s.Stop()

	group := service.NewServiceGroup()
	group.Add(s)
	fmt.Printf("Starting package-rpc at %s...\n", c.ListenOn)
	group.Start()
}
