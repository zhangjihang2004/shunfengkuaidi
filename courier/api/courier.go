package main

import (
	"flag"
	"fmt"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"

	"sfexpress/courier/api/internal/config"
	"sfexpress/courier/api/internal/handler"
	"sfexpress/courier/api/internal/svc"
)

var configFile = flag.String("f", "etc/courier-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	server.Use(ctx.Cors)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting courier-api server at %s:%d ...\n", c.Host, c.Port)
	server.Start()
}
