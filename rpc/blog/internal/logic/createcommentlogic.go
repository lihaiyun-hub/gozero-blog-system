package logic

import (
	"context"

	"blog.io/rpc/blog/blog"
	"blog.io/rpc/blog/internal/svc"
	"blog.io/rpc/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateCommentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCommentLogic {
	return &CreateCommentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateCommentLogic) CreateComment(in *blog.CreateCommentRequest) (*blog.CreateCommentResponse, error) {
	var post model.Post
	if err := l.svcCtx.Gorm.First(&post, in.PostId).Error; err != nil {
		return nil, err
	}
	var user model.User
	if err := l.svcCtx.Gorm.First(&user, in.UserId).Error; err != nil {
		return nil, err
	}
	var parentID *uint
	if in.ParentId != 0 {
		pid := uint(in.ParentId)
		parentID = &pid
	}
	c := model.Comment{
		Content:     in.Content,
		AuthorName:  user.Username,
		AuthorEmail: user.Email,
		AuthorURL:   "",
		Status:      "pending",
		PostID:      uint(in.PostId),
		ParentID:    parentID,
	}
	if err := l.svcCtx.Gorm.Create(&c).Error; err != nil {
		return nil, err
	}
	var pid int64
	if c.ParentID != nil {
		pid = int64(*c.ParentID)
	}
	out := &blog.Comment{
		Id:          int64(c.ID),
		Content:     c.Content,
		PostId:      int64(c.PostID),
		ParentId:    pid,
		Status:      blog.CommentStatus_COMMENT_STATUS_PENDING,
		AuthorName:  c.AuthorName,
		AuthorEmail: c.AuthorEmail,
		AuthorUrl:   c.AuthorURL,
		CreatedAt:   c.CreatedAt.Unix(),
		UpdatedAt:   c.UpdatedAt.Unix(),
	}
	return &blog.CreateCommentResponse{Comment: out}, nil
}
