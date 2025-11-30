package logic

import (
	"context"
	"fmt"
	"time"

	"blog.io/rpc/model"
	"blog.io/rpc/user/internal/svc"
	"blog.io/rpc/user/user"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *user.RegisterRequest) (*user.RegisterResponse, error) {
	var count int64
	if err := l.svcCtx.Gorm.Model(&model.User{}).
		Where("username = ?", in.Username).
		Or("email = ?", in.Email).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, fmt.Errorf("user exists")
	}
	hp, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &model.User{
		Username:  in.Username,
		Email:     in.Email,
		Password:  string(hp),
		FirstName: in.FirstName,
		LastName:  in.LastName,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := l.svcCtx.Gorm.Create(u).Error; err != nil {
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
	return &user.RegisterResponse{User: out}, nil
}
