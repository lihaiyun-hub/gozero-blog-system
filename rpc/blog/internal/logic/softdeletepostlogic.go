package logic

import (
    "context"
    "fmt"

    "blog.io/rpc/blog/blog"
    "blog.io/rpc/blog/internal/svc"
    "blog.io/rpc/model"

    "github.com/zeromicro/go-zero/core/logx"
)

type SoftDeletePostLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSoftDeletePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SoftDeletePostLogic {
	return &SoftDeletePostLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SoftDeletePostLogic) SoftDeletePost(in *blog.SoftDeletePostRequest) (*blog.SoftDeletePostResponse, error) {
    var p model.Post
    if err := l.svcCtx.Gorm.First(&p, in.Id).Error; err != nil {
        return nil, err
    }
    if p.UserID != uint(in.UserId) {
        return nil, fmt.Errorf("forbidden")
    }
    if err := l.svcCtx.Gorm.Delete(&p).Error; err != nil {
        return nil, err
    }
    return &blog.SoftDeletePostResponse{}, nil
}
