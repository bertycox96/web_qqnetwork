package data

import "gitlab.com/mpps/qqnetwork/internal/model"

type IFollowerRepository interface {
	Subscribe(follower model.Follower) error
	Unsubscribe(follower model.Follower) error
}
