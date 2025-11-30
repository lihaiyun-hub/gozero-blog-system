package logic

import (
    "context"

    "blog.io/rpc/model"
    "blog.io/rpc/user/internal/svc"
    "blog.io/rpc/user/user"

    "github.com/zeromicro/go-zero/core/logx"
)

type CheckUsernameLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCheckUsernameLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckUsernameLogic {
	return &CheckUsernameLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CheckUsernameLogic) CheckUsername(in *user.CheckUsernameRequest) (*user.CheckUsernameResponse, error) {
    var count int64
    if err := l.svcCtx.Gorm.Model(&model.User{}).Where("username = ?", in.Username).Count(&count).Error; err != nil {
        return nil, err
    }
    return &user.CheckUsernameResponse{Exists: count > 0}, nil
}
