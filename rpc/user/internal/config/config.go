package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf `yaml:",inline"`
	DataSource         string 
}
