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

type ListCommentsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListCommentsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCommentsLogic {
	return &ListCommentsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListCommentsLogic) ListComments(req *types.ListCommentsRequest) (resp *types.ListCommentsResponse, err error) {
	r, err := l.svcCtx.Blog.ListComments(l.ctx, &blogpb.ListCommentsRequest{
		PostId:     req.PostId,
		Pagination: &blogpb.Pagination{Page: req.Page, Limit: req.Limit},
		Status:     blogpb.CommentStatus(blogpb.CommentStatus_value[req.Status]),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListCommentsResponse{Total: r.GetTotal(), Page: r.GetPage(), Limit: r.GetLimit()}
	for _, c := range r.GetComments() {
		out.Comments = append(out.Comments, types.Comment{
			Id:          c.GetId(),
			Content:     c.GetContent(),
			PostId:      c.GetPostId(),
			ParentId:    c.GetParentId(),
			Status:      c.GetStatus().String(),
			AuthorName:  c.GetAuthorName(),
			AuthorEmail: c.GetAuthorEmail(),
			AuthorUrl:   c.GetAuthorUrl(),
			CreatedAt:   c.GetCreatedAt(),
			UpdatedAt:   c.GetUpdatedAt(),
		})
	}
	return out, nil
}
