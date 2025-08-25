package model

import "database/sql"

type Post struct {
	UserID       int64         `json:"user_id"`
	PostID       int64         `json:"post_id"`
	Message      string        `json:"message"`
	CreationDate int64         `json:"creation_date"`
	IsDeleted    bool          `json:"is_deleted"`
	SourcePostID sql.NullInt64 `json:"-"`
}

type PostView struct {
	Post
	RepostedFrom *PostView `json:"reposted_from"`
}

type CreatePost struct {
	Message      string `json:"message"`
	UserID       int64  `json:"-"`
	SourcePostID *int64 `json:"source_post_id"`
	CreationDate int64  `json:"-"`
}

type UpdatePost struct {
	PostID  int64  `json:"post_id"`
	Message string `json:"message"`
}
