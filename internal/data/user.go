package data

import "gitlab.com/mpps/qqnetwork/internal/model"

type IUserRepository interface {
	GetUserById(id int64) (model.User, error)
	GetSubscriptionsCount(id int64) (int64, error)
	GetSubscribersCount(id int64) (int64, error)
	GetSubscriptionsIds(id int64) ([]int64, error)
	GetSubscribersIds(id int64) ([]int64, error)
	UserExists(id int64) (bool, error)
	FindSimilarIds(text string) ([]int64, error)
	CreateUser(user model.CreateUser) (model.User, error)
	UpdateUser(user model.UpdateUser) (model.User, error)

	Transaction(fn func(IUserRepository) error) error
}
