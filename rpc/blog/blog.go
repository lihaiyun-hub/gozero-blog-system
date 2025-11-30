package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"blog.io/common/config"
	blogConfig "blog.io/rpc/blog/internal/config"
	"blog.io/rpc/blog/internal/server"
	"blog.io/rpc/blog/internal/svc"
	"blog.io/rpc/blog/blog"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var (
	configFile = flag.String("f", "etc/blog.yaml", "the config file")
	etcdHosts  = flag.String("etcd", "127.0.0.1:2379", "etcd hosts, comma separated")
	etcdKey    = flag.String("key", "/config/blog.rpc", "etcd config key")
)

func main() {
	flag.Parse()

	var c blogConfig.Config

	// 优先尝试从 etcd 加载
	log.Printf("Attempting to load config from etcd: hosts=%s, key=%s", *etcdHosts, *etcdKey)
	err := config.LoadFromEtcd(strings.Split(*etcdHosts, ","), *etcdKey, &c)
	if err != nil {
		log.Printf("Failed to load from etcd: %v. Falling back to local file: %s", err, *configFile)
		conf.MustLoad(*configFile, &c)
	} else {
		log.Println("Successfully loaded config from etcd")
	}

	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		blog.RegisterBlogServiceServer(grpcServer, server.NewBlogServiceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
