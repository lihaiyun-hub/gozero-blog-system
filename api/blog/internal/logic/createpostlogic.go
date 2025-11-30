// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"blog.io/api/blog/internal/svc"
	"blog.io/api/blog/internal/types"
	blogpb "blog.io/rpc/blog/blog"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePostLogic {
	return &CreatePostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreatePostLogic) CreatePost(req *types.CreatePostRequest) (resp *types.CreatePostResponse, err error) {
	r, err := l.svcCtx.Blog.CreatePost(l.ctx, &blogpb.CreatePostRequest{
		UserId:        req.UserId,
		Title:         req.Title,
		Content:       req.Content,
		Excerpt:       req.Excerpt,
		Slug:          req.Slug,
		Status:        blogpb.PostStatus(blogpb.PostStatus_value[req.Status]),
		CommentStatus: req.CommentStatus,
	})
	if err != nil {
		return nil, err
	}
	p := r.GetPost()
	return &types.CreatePostResponse{Post: types.Post{
		Id:            p.GetId(),
		Title:         p.GetTitle(),
		Content:       p.GetContent(),
		Excerpt:       p.GetExcerpt(),
		Slug:          p.GetSlug(),
		Status:        p.GetStatus().String(),
		CommentStatus: p.GetCommentStatus(),
		CommentCount:  p.GetCommentCount(),
		CreatedAt:     p.GetCreatedAt(),
		UpdatedAt:     p.GetUpdatedAt(),
		PublishedAt:   p.GetPublishedAt(),
		DeletedAt:     p.GetDeletedAt(),
		UserId:        p.GetUserId(),
	}}, nil
}
