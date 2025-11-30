package logic

import (
    "context"

    "blog.io/rpc/blog/blog"
    "blog.io/rpc/blog/internal/svc"
    "blog.io/rpc/model"

    "github.com/zeromicro/go-zero/core/logx"
)

type CreatePostLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePostLogic {
	return &CreatePostLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreatePostLogic) CreatePost(in *blog.CreatePostRequest) (*blog.CreatePostResponse, error) {
    var user model.User
    if err := l.svcCtx.Gorm.First(&user, in.UserId).Error; err != nil {
        return nil, err
    }
    var status string
    switch in.Status {
    case blog.PostStatus_POST_STATUS_DRAFT:
        status = "draft"
    case blog.PostStatus_POST_STATUS_PUBLISHED:
        status = "published"
    case blog.PostStatus_POST_STATUS_ARCHIVED:
        status = "archived"
    case blog.PostStatus_POST_STATUS_DELETED:
        status = "deleted"
    default:
        status = "draft"
    }
    p := model.Post{
        Title:         in.Title,
        Content:       in.Content,
        Excerpt:       in.Excerpt,
        Slug:          in.Slug,
        Status:        status,
        CommentStatus: in.CommentStatus,
        UserID:        uint(in.UserId),
    }
    if err := l.svcCtx.Gorm.Create(&p).Error; err != nil {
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
    return &blog.CreatePostResponse{Post: out}, nil
}
