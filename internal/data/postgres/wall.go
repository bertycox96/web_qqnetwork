package postgres

import (
	sq "github.com/Masterminds/squirrel"
	"gitlab.com/mpps/qqnetwork/internal/data"
	"gitlab.com/mpps/qqnetwork/internal/model"
)

func newWallRepository(db sq.BaseRunner) data.IWallRepository {
	return &wallRepository{
		db: sq.StatementBuilder.PlaceholderFormat(sq.Dollar).RunWith(db),
	}
}

type wallRepository struct {
	db sq.StatementBuilderType
}

func (w wallRepository) GetWall(userId int64) (model.Wall, error) {
	// TODO: implement me
	panic("implement me")
}
