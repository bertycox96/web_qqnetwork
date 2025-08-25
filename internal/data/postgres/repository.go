package postgres

import (
	"github.com/jmoiron/sqlx"
	"gitlab.com/mpps/qqnetwork/internal/data"
)

func NewRepository(db *sqlx.DB) data.IRepository {
	return data.IRepository{
		IUserRepository:     newUserRepository(db),
		IFollowerRepository: newFollowerRepository(db),
		IPostRepository:     newPostRepository(db),
		IWallRepository:     newWallRepository(db),
	}
}
