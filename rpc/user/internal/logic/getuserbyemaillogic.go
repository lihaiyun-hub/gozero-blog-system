package logic

import (
    "context"

    "blog.io/rpc/model"
    "blog.io/rpc/user/internal/svc"
    "blog.io/rpc/user/user"

    "github.com/zeromicro/go-zero/core/logx"
)

type GetUserByEmailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserByEmailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserByEmailLogic {
	return &GetUserByEmailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserByEmailLogic) GetUserByEmail(in *user.GetUserByEmailRequest) (*user.GetUserByEmailResponse, error) {
    var u model.User
    if err := l.svcCtx.Gorm.Where("email = ?", in.Email).First(&u).Error; err != nil {
        return nil, err
    }
    out := &user.User{
        Id:        int64(u.ID),
        Username:  u.Username,
        Email:     u.Email,
        FirstName: u.FirstName,
        LastName:  u.LastName,
        Avatar:    u.Avatar,
        Bio:       u.Bio,
        PostCount: int32(u.PostCount),
        CreatedAt: u.CreatedAt.Unix(),
        UpdatedAt: u.UpdatedAt.Unix(),
    }
    return &user.GetUserByEmailResponse{User: out}, nil
}
