package svc

import (
    "blog.io/rpc/blog/internal/config"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

type ServiceContext struct {
    Config config.Config
    Gorm   *gorm.DB
}

func NewServiceContext(c config.Config) *ServiceContext {
    db, err := gorm.Open(postgres.Open(c.DataSource), &gorm.Config{})
    if err != nil {
        panic(err)
    }
    return &ServiceContext{
        Config: c,
        Gorm:   db,
    }
}
