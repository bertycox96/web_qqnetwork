package postgres

import (
	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"
	"gitlab.com/mpps/qqnetwork/internal/data"
	"gitlab.com/mpps/qqnetwork/internal/model"
)

const postTableName = "posts"

func newPostRepository(db sq.BaseRunner) data.IPostRepository {
	return &postRepository{
		q:  sq.StatementBuilder.PlaceholderFormat(sq.Dollar).RunWith(db),
		db: db,
	}
}

type postRepository struct {
	q  sq.StatementBuilderType
	db sq.BaseRunner
}

func (p postRepository) Transaction(fn func(data.IPostRepository) error) error {
	tx, err := p.db.(*sqlx.DB).Begin()
	if err != nil {
		return errors.Wrap(err, "failed to begin tx")
	}

	if err = fn(newPostRepository(tx)); err != nil {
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

func (p postRepository) GetAllPosts(userID int64) ([]model.Post, error) {
	rows, err := p.q.
		Select("user_id", "post_id", "message", "creation_date", "source_post_id", "is_deleted").
		From(postTableName).
		Where(sq.Eq{"user_id": userID}).
		Query()

	defer func() {
		_ = rows.Close()
	}()

	if err != nil {
		return nil, errors.Wrap(err, "failed to get posts")
	}

	var posts []model.Post
	for rows.Next() {
		var post model.Post
		if err := rows.Scan(&post.UserID, &post.PostID, &post.Message, &post.CreationDate, &post.SourcePostID, &post.IsDeleted); err != nil {
			return nil, errors.Wrap(err, "failed to scan post")
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func (p postRepository) CreatePost(post model.CreatePost) (model.Post, error) {
	var returning model.Post
	err := p.q.
		Insert(postTableName).
		Columns("message", "user_id", "source_post_id", "creation_date").
		Values(post.Message, post.UserID, post.SourcePostID, post.CreationDate).
		Suffix("RETURNING post_id, message, user_id, source_post_id, creation_date, is_deleted").
		QueryRow().
		Scan(&returning.PostID, &returning.Message, &returning.UserID, &returning.SourcePostID, &returning.CreationDate, &returning.IsDeleted)
	if err != nil {
		return model.Post{}, err
	}

	return returning, nil
}

func (p postRepository) UpdatePost(post model.UpdatePost) (model.Post, error) {
	var returning model.Post
	err := p.q.
		Update(postTableName).
		Set("message", post.Message).
		Where(sq.Eq{"post_id": post.PostID}).
		Suffix("RETURNING post_id, message, user_id, source_post_id, creation_date, is_deleted").
		QueryRow().
		Scan(&returning.PostID, &returning.Message, &returning.UserID, &returning.SourcePostID, &returning.CreationDate, &returning.IsDeleted)
	if err != nil {
		return model.Post{}, err
	}

	return returning, nil
}

func (p postRepository) DeletePost(id int64) error {
	_, err := p.q.Update(postTableName).Set("is_deleted", true).Where(sq.Eq{"post_id": id}).Exec()
	return err
}

func (p postRepository) GetPostByID(postID int64) (model.Post, error) {
	var post model.Post
	err := p.q.
		Select("user_id", "post_id", "message", "creation_date", "source_post_id", "is_deleted").
		From(postTableName).
		Where(sq.Eq{"post_id": postID}).
		QueryRow().
		Scan(&post.UserID, &post.PostID, &post.Message, &post.CreationDate, &post.SourcePostID, &post.IsDeleted)

	if err != nil {
		return model.Post{}, errors.Wrap(err, "failed to get post by id")
	}

	return post, nil
}
