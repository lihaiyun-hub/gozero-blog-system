package logic

import (
    "context"
    "fmt"

    "blog.io/rpc/model"
    "blog.io/rpc/user/internal/svc"
    "blog.io/rpc/user/user"

    "github.com/zeromicro/go-zero/core/logx"
    "golang.org/x/crypto/bcrypt"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginLogic) Login(in *user.LoginRequest) (*user.LoginResponse, error) {
    var u model.User
    if err := l.svcCtx.Gorm.Where("email = ?", in.Email).First(&u).Error; err != nil {
        return nil, fmt.Errorf("invalid credentials")
    }
    if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.Password)); err != nil {
        return nil, fmt.Errorf("invalid credentials")
    }
    return &user.LoginResponse{UserId: int64(u.ID)}, nil
}
