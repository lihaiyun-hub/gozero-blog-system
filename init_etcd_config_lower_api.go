package main

import (
	"context"
	"fmt"
	"log"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

func main() {
	// 连接 etcd
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"127.0.0.1:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	configContent := `name: blog-api
host: 0.0.0.0
port: 8888
blogrpc:
  etcd:
    hosts:
      - 127.0.0.1:2379
    key: blog.rpc
userrpc:
  etcd:
    hosts:
      - 127.0.0.1:2379
    key: user.rpc
jwtauth:
  accesssecret: zxzxczcasda
  accessexpire: 604800
`

	key := "/config/blog-api"
	_, err = cli.Put(context.Background(), key, configContent)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Successfully wrote LOWERCASE config to etcd key: %s\n", key)
}
