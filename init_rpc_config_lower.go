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

	blogConfig := `name: blog.rpc
listenon: 0.0.0.0:8082
etcd:
  hosts:
    - 127.0.0.1:2379
  key: blog.rpc
datasource: postgres://postgres:123456@127.0.0.1:5432/postgres?sslmode=disable
`
	blogKey := "/config/blog.rpc"
	if _, err := cli.Put(context.Background(), blogKey, blogConfig); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Successfully wrote LOWERCASE config to %s\n", blogKey)

	userConfig := `name: user.rpc
listenon: 0.0.0.0:8081
etcd:
  hosts:
    - 127.0.0.1:2379
  key: user.rpc
datasource: postgres://postgres:123456@127.0.0.1:5432/postgres?sslmode=disable
`
	userKey := "/config/user.rpc"
	if _, err := cli.Put(context.Background(), userKey, userConfig); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Successfully wrote LOWERCASE config to %s\n", userKey)
}
