package main

import (
	"flag"
	"fmt"

	"sfexpress/courier/rpc/internal/config"
	"sfexpress/courier/rpc/internal/server"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/common"
	"sfexpress/courier/rpc/pb/feedback"
	"sfexpress/courier/rpc/pb/courier"
	"sfexpress/courier/rpc/pb/delivery"
	"sfexpress/courier/rpc/pb/message"
	"sfexpress/courier/rpc/pb/pickup"
	"sfexpress/courier/rpc/pb/stat"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/courier.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		courier.RegisterCourierServer(grpcServer, server.NewCourierServer(ctx))
		pickup.RegisterPickupServer(grpcServer, server.NewPickupServer(ctx))
		delivery.RegisterDeliveryServer(grpcServer, server.NewDeliveryServer(ctx))
		common.RegisterCommonServer(grpcServer, server.NewCommonServer(ctx))
		message.RegisterMessageServer(grpcServer, server.NewMessageServer(ctx))
		stat.RegisterStatServer(grpcServer, server.NewStatServer(ctx))
		feedback.RegisterFeedbackServer(grpcServer, server.NewFeedbackServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
