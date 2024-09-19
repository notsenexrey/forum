package models

type User struct {
	UserID   int64  `gorm:"column:user_id;primaryKey;autoIncrement" json:"user_id"`
	Tag      string `gorm:"column:user_tag;unique" json:"user_tag"`
	Username string `gorm:"column:user_name" json:"user_name"`
}

func (User) TableName() string {
	return "users"
}

type Post struct {
	PostID   int64  `gorm:"column:post_id;primaryKey;autoIncrement" json:"post_id"`
	Content  string `gorm:"column:post_content" json:"content"`
	ThreadID int64  `gorm:"column:thread_id" json:"thread_id"`
	AuthorID int64  `gorm:"column:post_author_id" json:"author_id"`
	Author   User
	Thread   Thread
}

func (Post) TableName() string {
	return "posts"
}

type Thread struct {
	ThreadID   int64  `gorm:"column:thread_id;primaryKey;autoIncrement" json:"thread_id"`
	Title      string `gorm:"column:thread_title" json:"thread_title"`
	CategoryID int64  `gorm:"column:category_id" json:"category_id"`
	Category   Category
}

func (Thread) TableName() string {
	return "threads"
}

type Category struct {
	CategoryID  int64  `gorm:"column:category_id;primaryKey;autoIncrement" json:"category_id"`
	Title       string `gorm:"column:category_title" json:"category_title"`
	Description string `gorm:"column:category_description" json:"category_description"`
	IsHidden    bool   `gorm:"column:category_hidden;default:false;" json:"category_hidden"`
}

func (Category) TableName() string {
	return "category"
}
