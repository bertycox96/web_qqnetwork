package postgres

import (
	sq "github.com/Masterminds/squirrel"
	"gitlab.com/mpps/qqnetwork/internal/data"
	"gitlab.com/mpps/qqnetwork/internal/model"
)

const followerTableName = "followers"

func newFollowerRepository(db sq.BaseRunner) data.IFollowerRepository {
	return &followerRepository{
		q:  sq.StatementBuilder.PlaceholderFormat(sq.Dollar).RunWith(db),
		db: db,
	}
}

type followerRepository struct {
	q  sq.StatementBuilderType
	db sq.BaseRunner
}

func (f followerRepository) Subscribe(follower model.Follower) error {
	_, err := f.q.
		Insert(followerTableName).
		Columns("source_id", "target_id").
		Values(follower.SourceID, follower.TargetID).
		Exec()

	return err
}

func (f followerRepository) Unsubscribe(follower model.Follower) error {
	_, err := f.q.
		Delete(followerTableName).
		Where(sq.Eq{"source_id": follower.SourceID, "target_id": follower.TargetID}).
		Exec()

	return err
}
