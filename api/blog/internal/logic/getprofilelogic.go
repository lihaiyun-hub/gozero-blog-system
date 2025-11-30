// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"blog.io/api/blog/internal/svc"
	"blog.io/api/blog/internal/types"
	userpb "blog.io/rpc/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProfileLogic {
	return &GetProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetProfileLogic) GetProfile(req *types.GetProfileRequest) (resp *types.GetProfileResponse, err error) {
	r, err := l.svcCtx.User.GetProfile(l.ctx, &userpb.GetProfileRequest{UserId: req.UserId})
	if err != nil {
		return nil, err
	}
	u := r.GetUser()
	return &types.GetProfileResponse{
		Id:        u.GetId(),
		Username:  u.GetUsername(),
		Email:     u.GetEmail(),
		FirstName: u.GetFirstName(),
		LastName:  u.GetLastName(),
		Avatar:    u.GetAvatar(),
		Bio:       u.GetBio(),
		PostCount: u.GetPostCount(),
		CreatedAt: u.GetCreatedAt(),
		UpdatedAt: u.GetUpdatedAt(),
	}, nil
}
