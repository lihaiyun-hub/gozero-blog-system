package config

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/conf"
	clientv3 "go.etcd.io/etcd/client/v3"
	"gopkg.in/yaml.v2"
)

// LoadFromEtcd 从 etcd 加载配置到 v 中
func LoadFromEtcd(endpoints []string, key string, v interface{}) error {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to etcd: %v", err)
	}
	defer cli.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := cli.Get(ctx, key)
	if err != nil {
		return fmt.Errorf("failed to get config from etcd: %v", err)
	}

	if len(resp.Kvs) == 0 {
		return fmt.Errorf("config key %s not found in etcd", key)
	}

	// 打印一下读取到的内容，方便调试
	fmt.Printf("DEBUG: Config content from etcd:\n%s\n", string(resp.Kvs[0].Value))

	if err := conf.LoadFromYamlBytes(resp.Kvs[0].Value, v); err != nil {
		return fmt.Errorf("failed to unmarshal config: %v", err)
	}
	_ = yaml.Unmarshal(resp.Kvs[0].Value, v)

	return nil
}
