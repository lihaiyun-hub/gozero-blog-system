// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"blog.io/api/blog/internal/config"
	"blog.io/rpc/blog/blogservice"
	"blog.io/rpc/user/userservice"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config config.Config
	Blog   blogservice.BlogService
	User   userservice.UserService
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
		Blog:   blogservice.NewBlogService(zrpc.MustNewClient(c.BlogRpc)),
		User:   userservice.NewUserService(zrpc.MustNewClient(c.UserRpc)),
	}
}
