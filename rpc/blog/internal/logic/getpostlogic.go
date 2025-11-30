package logic

import (
    "context"

    "blog.io/rpc/blog/blog"
    "blog.io/rpc/blog/internal/svc"
    "blog.io/rpc/model"

    "github.com/zeromicro/go-zero/core/logx"
)

type GetPostLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPostLogic {
	return &GetPostLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetPostLogic) GetPost(in *blog.GetPostRequest) (*blog.GetPostResponse, error) {
    var p model.Post
    if err := l.svcCtx.Gorm.First(&p, in.Id).Error; err != nil {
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
    status := blog.PostStatus_POST_STATUS_UNSPECIFIED
    switch p.Status {
    case "draft":
        status = blog.PostStatus_POST_STATUS_DRAFT
    case "published":
        status = blog.PostStatus_POST_STATUS_PUBLISHED
    case "archived":
        status = blog.PostStatus_POST_STATUS_ARCHIVED
    case "deleted":
        status = blog.PostStatus_POST_STATUS_DELETED
    }
    out := &blog.Post{
        Id:            int64(p.ID),
        Title:         p.Title,
        Content:       p.Content,
        Excerpt:       p.Excerpt,
        Slug:          p.Slug,
        Status:        status,
        CommentStatus: p.CommentStatus,
        CommentCount:  int32(p.CommentCount),
        CreatedAt:     p.CreatedAt.Unix(),
        UpdatedAt:     p.UpdatedAt.Unix(),
        PublishedAt:   publishedAt,
        DeletedAt:     deletedAt,
        UserId:        int64(p.UserID),
    }
    return &blog.GetPostResponse{Post: out}, nil
}
