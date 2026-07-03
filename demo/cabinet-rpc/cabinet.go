package main

import (
	"flag"
	"fmt"

	"demo/cabinet-rpc/internal/config"
	"demo/cabinet-rpc/internal/server"
	"demo/cabinet-rpc/internal/svc"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/cabinet.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		cabinet.RegisterCabinetServer(grpcServer, server.NewCabinetServer(ctx))
		reflection.Register(grpcServer)
	})
	defer s.Stop()

	group := service.NewServiceGroup()
	group.Add(s)
	fmt.Printf("Starting cabinet-rpc at %s...\n", c.ListenOn)
	group.Start()
}
