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

type ListUserPostsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListUserPostsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserPostsLogic {
	return &ListUserPostsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListUserPostsLogic) ListUserPosts(req *types.ListUserPostsRequest) (resp *types.ListUserPostsResponse, err error) {
	r, err := l.svcCtx.Blog.ListUserPosts(l.ctx, &blogpb.ListUserPostsRequest{
		UserId:     req.UserId,
		Pagination: &blogpb.Pagination{Page: req.Page, Limit: req.Limit},
		Status:     blogpb.PostStatus(blogpb.PostStatus_value[req.Status]),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListUserPostsResponse{Total: r.GetTotal(), Page: r.GetPage(), Limit: r.GetLimit()}
	for _, p := range r.GetPosts() {
		out.Posts = append(out.Posts, types.Post{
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
		})
	}
	return out, nil
}
