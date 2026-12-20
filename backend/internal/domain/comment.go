package domain

import "time"

type Comment struct {
	Id         string
	PostID     string
	AuthorID   string
	AuthorName string
	Body       string
	CreatedAt  time.Time
	UpdatedAt  *time.Time
}

type CommentPage struct {
	Items      []Comment
	TotalCount int32
	TotalPages int32
}
