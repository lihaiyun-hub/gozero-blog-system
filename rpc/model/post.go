package model
import (
	// "fmt"
	// "log"
	// "os"
	// "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"time"
)



// Post 文章模型
type Post struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Title       string     `gorm:"size:200;not null" json:"title"`
	Content     string     `gorm:"type:text;not null" json:"content"`
	Excerpt     string     `gorm:"size:500" json:"excerpt"`
	Slug        string     `gorm:"size:220;not null;uniqueIndex" json:"slug"`
	Status      string     `gorm:"size:20;default:'draft'" json:"status"` // draft, published, archived, deleted
	CommentStatus string   `gorm:"size:20;default:'无评论'" json:"comment_status"` // 新增：评论状态
	CommentCount int       `gorm:"default:0" json:"comment_count"` // 新增：评论数量统计
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"` // 软删除字段

	// 外键：关联用户
	UserID uint `gorm:"not null;index" json:"user_id"`
	User   User `gorm:"foreignKey:UserID" json:"user,omitempty"`

	// 一对多关系：一篇文章可以有多个评论
	Comments []Comment `gorm:"foreignKey:PostID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"comments,omitempty"`
}

func (Post) TableName() string { return "public.posts" }