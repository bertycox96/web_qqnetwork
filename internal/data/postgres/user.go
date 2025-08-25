package postgres

import (
	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"
	"gitlab.com/mpps/qqnetwork/internal/data"
	"gitlab.com/mpps/qqnetwork/internal/model"
)

const userTableName = "users"

func newUserRepository(db sq.BaseRunner) data.IUserRepository {
	return &userRepository{
		q:  sq.StatementBuilder.PlaceholderFormat(sq.Dollar).RunWith(db),
		db: db,
	}
}

type userRepository struct {
	q  sq.StatementBuilderType
	db sq.BaseRunner
}

func (u userRepository) Transaction(fn func(data.IUserRepository) error) error {
	tx, err := u.db.(*sqlx.DB).Begin()
	if err != nil {
		return errors.Wrap(err, "failed to begin tx")
	}

	if err = fn(newUserRepository(tx)); err != nil {
		if err := tx.Rollback(); err != nil {
			return errors.Wrap(err, "failed to rollback")
		}
		return errors.Wrap(err, "tx failed")
	}

	if err = tx.Commit(); err != nil {
		return errors.Wrap(err, "failed to commit")
	}

	return nil
}

func (u userRepository) UserExists(id int64) (bool, error) {
	rows, err := u.q.
		Select("*").
		From(userTableName).
		Where(sq.Eq{"user_id": id}).
		Query()

	defer func() {
		_ = rows.Close()
	}()

	if err != nil {
		return false, err
	}

	return rows.Next(), nil
}

func (u userRepository) GetUserById(id int64) (model.User, error) {
	var user model.User
	if err := u.q.
		Select("user_id", "name", "surname", "username", "avatar_link").
		From(userTableName).
		Where(sq.Eq{"user_id": id}).
		QueryRow().
		Scan(&user.ID, &user.Name, &user.Surname, &user.Username, &user.AvatarLink); err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (u userRepository) GetSubscribersCount(id int64) (int64, error) {
	var subscribersCount int64
	if err := u.q.
		Select("COUNT(*)").
		From(followerTableName).
		Where(sq.Eq{"target_id": id}).
		QueryRow().
		Scan(&subscribersCount); err != nil {
		return 0, err
	}
	return subscribersCount, nil
}

func (u userRepository) GetSubscriptionsCount(id int64) (int64, error) {
	var subscriptionsCount int64
	if err := u.q.
		Select("COUNT(*)").
		From(followerTableName).
		Where(sq.Eq{"source_id": id}).
		QueryRow().
		Scan(&subscriptionsCount); err != nil {
		return 0, err
	}
	return subscriptionsCount, nil
}

func (u userRepository) GetSubscriptionsIds(id int64) ([]int64, error) {
	var ids []int64
	rows, err := u.q.
		Select("target_id").
		From(followerTableName).
		Where(sq.Eq{"source_id": id}).
		Query()

	defer func() {
		_ = rows.Close()
	}()

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var current int64
		if err := rows.Scan(&current); err != nil {
			return nil, err
		}
		ids = append(ids, current)
	}

	return ids, nil
}

func (u userRepository) GetSubscribersIds(id int64) ([]int64, error) {
	var ids []int64
	rows, err := u.q.
		Select("source_id").
		From(followerTableName).
		Where(sq.Eq{"target_id": id}).
		Query()

	defer func() {
		_ = rows.Close()
	}()

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var current int64
		if err := rows.Scan(&current); err != nil {
			return nil, err
		}
		ids = append(ids, current)
	}

	return ids, nil
}

func (u userRepository) FindSimilarIds(text string) ([]int64, error) {
	pattern := "%" + text + "%"

	rows, err := u.q.
		Select("user_id").
		From(userTableName).
		Where(sq.Or{
			sq.Like{"name": pattern},
			sq.Like{"surname": pattern},
			sq.Like{"username": pattern},
		}).Query()

	defer func() {
		_ = rows.Close()
	}()

	if err != nil {
		return nil, err
	}

	var ids []int64
	for rows.Next() {
		var current int64
		if err := rows.Scan(&current); err != nil {
			return nil, err
		}
		ids = append(ids, current)
	}

	return ids, nil
}

func (u userRepository) CreateUser(user model.CreateUser) (model.User, error) {
	var returning model.User
	err := u.q.
		Insert(userTableName).
		Columns("username", "name", "surname", "email", "password", "role_id", "avatar_link").
		Values(user.Username, user.Name, user.Surname, user.Email, user.Password, user.RoleID, user.AvatarLink).
		Suffix("RETURNING user_id, name, surname, username, avatar_link").
		QueryRow().
		Scan(&returning.ID, &returning.Name, &returning.Surname, &returning.Username, &returning.AvatarLink)
	if err != nil {
		return model.User{}, err
	}

	return returning, nil
}

func (u userRepository) UpdateUser(user model.UpdateUser) (model.User, error) {
	var returning model.User
	err := u.q.
		Update(userTableName).
		SetMap(user.Map()).
		Where(sq.Eq{"user_id": user.ID}).
		Suffix("RETURNING user_id, name, surname, username, avatar_link").
		QueryRow().
		Scan(&returning.ID, &returning.Name, &returning.Surname, &returning.Username, &returning.AvatarLink)
	if err != nil {
		return model.User{}, err
	}

	return returning, nil
}
