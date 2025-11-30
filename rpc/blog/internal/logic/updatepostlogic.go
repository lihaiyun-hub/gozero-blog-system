package logic

import (
	"context"
	"fmt"

	"blog.io/rpc/blog/blog"
	"blog.io/rpc/blog/internal/svc"
	"blog.io/rpc/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePostLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePostLogic {
	return &UpdatePostLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdatePostLogic) UpdatePost(in *blog.UpdatePostRequest) (*blog.UpdatePostResponse, error) {
	var p model.Post
	if err := l.svcCtx.Gorm.First(&p, in.Id).Error; err != nil {
		return nil, err
	}
	if p.UserID != uint(in.UserId) {
		return nil, fmt.Errorf("forbidden")
	}
	p.Title = in.Title
	p.Content = in.Content
	p.Excerpt = in.Excerpt
	switch in.Status {
	case blog.PostStatus_POST_STATUS_DRAFT:
		p.Status = "draft"
	case blog.PostStatus_POST_STATUS_PUBLISHED:
		p.Status = "published"
	case blog.PostStatus_POST_STATUS_ARCHIVED:
		p.Status = "archived"
	case blog.PostStatus_POST_STATUS_DELETED:
		p.Status = "deleted"
	}
	p.CommentStatus = in.CommentStatus
	if err := l.svcCtx.Gorm.Save(&p).Error; err != nil {
		return nil, err
	}
	var publishedAt int64
	if p.PublishedAt != nil {
		publishedAt = p.PublishedAt.Unix()
	}
	var deletedAt int64
	if p.DeletedAt.Valid {
		deletedAt = p.DeletedAt.Time.Unix()
	}
	out := &blog.Post{
		Id:            int64(p.ID),
		Title:         p.Title,
		Content:       p.Content,
		Excerpt:       p.Excerpt,
		Slug:          p.Slug,
		Status:        in.Status,
		CommentStatus: p.CommentStatus,
		CommentCount:  int32(p.CommentCount),
		CreatedAt:     p.CreatedAt.Unix(),
		UpdatedAt:     p.UpdatedAt.Unix(),
		PublishedAt:   publishedAt,
		DeletedAt:     deletedAt,
		UserId:        int64(p.UserID),
	}
	return &blog.UpdatePostResponse{Post: out}, nil
}
