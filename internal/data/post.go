package data

import "gitlab.com/mpps/qqnetwork/internal/model"

type IPostRepository interface {
	GetPostByID(postID int64) (model.Post, error)
	GetAllPosts(userID int64) ([]model.Post, error)
	CreatePost(post model.CreatePost) (model.Post, error)
	UpdatePost(post model.UpdatePost) (model.Post, error)
	DeletePost(id int64) error

	Transaction(fn func(IPostRepository) error) error
}
