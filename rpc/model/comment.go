package model
import (
	// "fmt"
	// "log"
	// "os"
	// "gorm.io/driver/postgres"
	// "gorm.io/gorm"
	"time"
)
// Comment 评论模型
type Comment struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Content     string    `gorm:"type:text;not null" json:"content"`
	AuthorName  string    `gorm:"size:100;not null" json:"author_name"`
	AuthorEmail string    `gorm:"size:100;not null" json:"author_email"`
	AuthorURL   string    `gorm:"size:255" json:"author_url,omitempty"`
	Status      string    `gorm:"size:20;default:'pending'" json:"status"` // pending, approved, rejected
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// 外键：关联文章
	PostID uint `gorm:"not null;index" json:"post_id"`
	Post   Post `gorm:"foreignKey:PostID" json:"post,omitempty"`

	// 自引用关系：支持评论回复
	ParentID *uint     `gorm:"index" json:"parent_id,omitempty"`
	Replies  []Comment `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"replies,omitempty"`
}

func (Comment) TableName() string { return "public.comments" }