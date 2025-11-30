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

type CreateCommentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCommentLogic {
	return &CreateCommentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateCommentLogic) CreateComment(req *types.CreateCommentRequest) (resp *types.CreateCommentResponse, err error) {
    r, err := l.svcCtx.Blog.CreateComment(l.ctx, &blogpb.CreateCommentRequest{
        UserId: req.UserId,
        PostId: req.PostId,
        Content: req.Content,
        ParentId: req.ParentId,
    })
    if err != nil {
        return nil, err
    }
    c := r.GetComment()
    return &types.CreateCommentResponse{Comment: types.Comment{
        Id: c.GetId(),
        Content: c.GetContent(),
        PostId: c.GetPostId(),
        ParentId: c.GetParentId(),
        Status: c.GetStatus().String(),
        AuthorName: c.GetAuthorName(),
        AuthorEmail: c.GetAuthorEmail(),
        AuthorUrl: c.GetAuthorUrl(),
        CreatedAt: c.GetCreatedAt(),
        UpdatedAt: c.GetUpdatedAt(),
    }}, nil
}
