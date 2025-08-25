package post

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"gitlab.com/mpps/qqnetwork/internal/app/middlewares"
	"gitlab.com/mpps/qqnetwork/internal/app/services"
	"gitlab.com/mpps/qqnetwork/internal/data"
	"gitlab.com/mpps/qqnetwork/internal/model"
)

func NewService() services.PostService {
	return &service{}
}

type service struct {
}

func (s *service) GetAllPosts(ctx echo.Context) error {
	userID, err := GetUserIDFromQuery(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}
	middlewares.Logger(ctx).WithField("user_id", userID).Debug("got user id")

	var wall []model.PostView
	err = middlewares.PostRepository(ctx).Transaction(func(r data.IPostRepository) error {
		posts, err := r.GetAllPosts(userID)
		if err != nil {
			return errors.Wrap(err, "failed to get posts")
		}

		for _, post := range posts {
			viewPost, err := buildPostRecursively(r, post)
			if err != nil {
				return errors.Wrap(err, "failed to build post recursively")
			}
			wall = append(wall, viewPost)
		}

		return nil
	})
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	middlewares.Logger(ctx).WithField("wall", wall).Debug("got posts")

	return ctx.JSONPretty(http.StatusOK, services.NewSuccessResponseWithData(wall), "  ")
}

func (s *service) CreatePost(ctx echo.Context) error {
	post := model.CreatePost{
		UserID:       middlewares.MockedJWTUserID(ctx),
		CreationDate: time.Now().Unix(),
	}

	if err := ctx.Bind(&post); err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}

	var viewPost model.PostView
	err := middlewares.PostRepository(ctx).Transaction(func(r data.IPostRepository) error {
		created, err := r.CreatePost(post)
		if err != nil {
			return errors.Wrap(err, "failed to create post")
		}

		viewPost, err = buildPostRecursively(r, created)

		return err
	})

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	return ctx.JSON(http.StatusCreated, services.NewSuccessResponseWithData(viewPost))
}

func (s *service) UpdatePost(ctx echo.Context) error {
	postID, err := GetPostIDFromParam(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}

	post := model.UpdatePost{
		PostID: postID,
	}

	if err := ctx.Bind(&post); err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}

	var viewPost model.PostView
	err = middlewares.PostRepository(ctx).Transaction(func(r data.IPostRepository) error {
		postToUpdate, err := r.GetPostByID(postID)
		if err != nil {
			return errors.Wrap(err, "failed to get post by id")
		}

		middlewares.Logger(ctx).WithFields(logrus.Fields{
			"jwt_user_id":    middlewares.MockedJWTUserID(ctx),
			"post_to_update": postToUpdate,
		}).Debug("checking allowances...")

		if postToUpdate.UserID != middlewares.MockedJWTUserID(ctx) {
			return errors.New("not allowed")
		}

		updated, err := r.UpdatePost(post)
		if err != nil {
			return errors.Wrap(err, "failed to create post")
		}

		viewPost, err = buildPostRecursively(r, updated)

		return err
	})

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	return ctx.JSON(http.StatusOK, services.NewSuccessResponseWithData(viewPost))
}

func (s *service) DeletePost(ctx echo.Context) error {
	postID, err := GetPostIDFromParam(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}

	err = middlewares.PostRepository(ctx).Transaction(func(r data.IPostRepository) error {
		postToDelete, err := r.GetPostByID(postID)
		if err != nil {
			return errors.Wrap(err, "failed to get post by id")
		}
		middlewares.Logger(ctx).WithFields(logrus.Fields{
			"jwt_user_id":    middlewares.MockedJWTUserID(ctx),
			"post_to_delete": postToDelete,
		}).Debug("checking allowances...")

		if postToDelete.UserID != middlewares.MockedJWTUserID(ctx) {
			return errors.New("not allowed")
		}

		return middlewares.PostRepository(ctx).DeletePost(postID)
	})

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	return ctx.NoContent(http.StatusNoContent)
}

func buildPostRecursively(r data.IPostRepository, initPost model.Post) (model.PostView, error) {
	post := model.PostView{
		Post: initPost,
	}
	ptr := &post

	for ptr.SourcePostID.Valid {
		sourcePost, err := r.GetPostByID(ptr.SourcePostID.Int64)
		if err != nil {
			return model.PostView{}, errors.Wrap(err, "failed to get source post")
		}
		ptr.RepostedFrom = &model.PostView{
			Post: sourcePost,
		}
		ptr = ptr.RepostedFrom
	}

	return post, nil
}
