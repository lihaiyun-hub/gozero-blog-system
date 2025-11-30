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

type UpdatePostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePostLogic {
	return &UpdatePostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdatePostLogic) UpdatePost(req *types.UpdatePostRequest) (resp *types.UpdatePostResponse, err error) {
	r, err := l.svcCtx.Blog.UpdatePost(l.ctx, &blogpb.UpdatePostRequest{
		Id:            req.Id,
		UserId:        req.UserId,
		Title:         req.Title,
		Content:       req.Content,
		Excerpt:       req.Excerpt,
		Status:        blogpb.PostStatus(blogpb.PostStatus_value[req.Status]),
		CommentStatus: req.CommentStatus,
	})
	if err != nil {
		return nil, err
	}
	p := r.GetPost()
	return &types.UpdatePostResponse{Post: types.Post{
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
