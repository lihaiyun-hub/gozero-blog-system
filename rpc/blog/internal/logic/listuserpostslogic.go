package logic

import (
    "context"

    "blog.io/rpc/blog/blog"
    "blog.io/rpc/blog/internal/svc"
    "blog.io/rpc/model"

    "github.com/zeromicro/go-zero/core/logx"
)

type ListUserPostsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListUserPostsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserPostsLogic {
	return &ListUserPostsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListUserPostsLogic) ListUserPosts(in *blog.ListUserPostsRequest) (*blog.ListUserPostsResponse, error) {
    var posts []model.Post
    q := l.svcCtx.Gorm.Model(&model.Post{}).Where("user_id = ?", in.UserId)
    switch in.Status {
    case blog.PostStatus_POST_STATUS_DRAFT:
        q = q.Where("status = ?", "draft")
    case blog.PostStatus_POST_STATUS_PUBLISHED:
        q = q.Where("status = ?", "published")
    case blog.PostStatus_POST_STATUS_ARCHIVED:
        q = q.Where("status = ?", "archived")
    case blog.PostStatus_POST_STATUS_DELETED:
        q = q.Where("status = ?", "deleted")
    }
    var total int64
    if err := q.Count(&total).Error; err != nil {
        return nil, err
    }
    page := in.GetPagination().GetPage()
    limit := in.GetPagination().GetLimit()
    if limit <= 0 {
        limit = 10
    }
    if page <= 0 {
        page = 1
    }
    if err := q.Order("id DESC").Limit(int(limit)).Offset(int((page-1)*limit)).Find(&posts).Error; err != nil {
        return nil, err
    }
    resp := &blog.ListUserPostsResponse{Total: total, Page: page, Limit: limit}
    for _, p := range posts {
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
        resp.Posts = append(resp.Posts, &blog.Post{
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
        })
    }
    return resp, nil
}
