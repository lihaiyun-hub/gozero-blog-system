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

type ListPostsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPostsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPostsLogic {
	return &ListPostsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListPostsLogic) ListPosts(req *types.ListPostsRequest) (resp *types.ListPostsResponse, err error) {
	r, err := l.svcCtx.Blog.ListPosts(l.ctx, &blogpb.ListPostsRequest{
		Pagination: &blogpb.Pagination{Page: req.Page, Limit: req.Limit},
		Status:     blogpb.PostStatus(blogpb.PostStatus_value[req.Status]),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListPostsResponse{Total: r.GetTotal(), Page: r.GetPage(), Limit: r.GetLimit()}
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
