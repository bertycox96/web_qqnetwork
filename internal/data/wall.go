package data

import "gitlab.com/mpps/qqnetwork/internal/model"

type IWallRepository interface {
	GetWall(userId int64) (model.Wall, error)
}
