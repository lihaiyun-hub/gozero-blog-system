package logic

import (
    "context"

    "blog.io/rpc/blog/blog"
    "blog.io/rpc/blog/internal/svc"
    "blog.io/rpc/model"

    "github.com/zeromicro/go-zero/core/logx"
)

type ListCommentsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCommentsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCommentsLogic {
	return &ListCommentsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListCommentsLogic) ListComments(in *blog.ListCommentsRequest) (*blog.ListCommentsResponse, error) {
    var comments []model.Comment
    q := l.svcCtx.Gorm.Model(&model.Comment{}).Where("post_id = ?", in.PostId)
    switch in.Status {
    case blog.CommentStatus_COMMENT_STATUS_PENDING:
        q = q.Where("status = ?", "pending")
    case blog.CommentStatus_COMMENT_STATUS_APPROVED:
        q = q.Where("status = ?", "approved")
    case blog.CommentStatus_COMMENT_STATUS_REJECTED:
        q = q.Where("status = ?", "rejected")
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
    if err := q.Order("id ASC").Limit(int(limit)).Offset(int((page-1)*limit)).Find(&comments).Error; err != nil {
        return nil, err
    }
    resp := &blog.ListCommentsResponse{Total: total, Page: page, Limit: limit}
    for _, c := range comments {
        var pid int64
        if c.ParentID != nil {
            pid = int64(*c.ParentID)
        }
        status := blog.CommentStatus_COMMENT_STATUS_UNSPECIFIED
        switch c.Status {
        case "pending":
            status = blog.CommentStatus_COMMENT_STATUS_PENDING
        case "approved":
            status = blog.CommentStatus_COMMENT_STATUS_APPROVED
        case "rejected":
            status = blog.CommentStatus_COMMENT_STATUS_REJECTED
        }
        resp.Comments = append(resp.Comments, &blog.Comment{
            Id:          int64(c.ID),
            Content:     c.Content,
            PostId:      int64(c.PostID),
            ParentId:    pid,
            Status:      status,
            AuthorName:  c.AuthorName,
            AuthorEmail: c.AuthorEmail,
            AuthorUrl:   c.AuthorURL,
            CreatedAt:   c.CreatedAt.Unix(),
            UpdatedAt:   c.UpdatedAt.Unix(),
        })
    }
    return resp, nil
}
