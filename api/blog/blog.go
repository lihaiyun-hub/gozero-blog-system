// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"blog.io/api/blog/internal/config"
	"blog.io/api/blog/internal/handler"
	"blog.io/api/blog/internal/svc"
	common "blog.io/common/config"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var (
	configFile = flag.String("f", "etc/blog-api.yaml", "the config file")
	etcdHosts  = flag.String("etcd", "127.0.0.1:2379", "etcd hosts, comma separated")
	etcdKey    = flag.String("key", "/config/blog-api", "etcd config key")
)

func main() {
	flag.Parse()

	var c config.Config
	
	// 优先尝试从 etcd 加载
	log.Printf("Attempting to load config from etcd: hosts=%s, key=%s", *etcdHosts, *etcdKey)
	err := common.LoadFromEtcd(strings.Split(*etcdHosts, ","), *etcdKey, &c)
	if err != nil {
		log.Printf("Failed to load from etcd: %v. Falling back to local file: %s", err, *configFile)
		conf.MustLoad(*configFile, &c)
	} else {
		log.Println("Successfully loaded config from etcd")
	}

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
