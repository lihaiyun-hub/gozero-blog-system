package logic

import (
    "context"

    "blog.io/rpc/model"
    "blog.io/rpc/user/internal/svc"
    "blog.io/rpc/user/user"

    "github.com/zeromicro/go-zero/core/logx"
)

type GetUserByIDLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserByIDLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserByIDLogic {
	return &GetUserByIDLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserByIDLogic) GetUserByID(in *user.GetUserByIDRequest) (*user.GetUserByIDResponse, error) {
    var u model.User
    if err := l.svcCtx.Gorm.First(&u, in.Id).Error; err != nil {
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
    return &user.GetUserByIDResponse{User: out}, nil
}
