package user

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/pkg/errors"
	"gitlab.com/mpps/qqnetwork/internal/app/middlewares"
	"gitlab.com/mpps/qqnetwork/internal/app/services"
	"gitlab.com/mpps/qqnetwork/internal/data"
	"gitlab.com/mpps/qqnetwork/internal/model"
)

func NewService() services.UserService {
	return &service{}
}

type service struct {
}

func (s *service) GetUserById(ctx echo.Context) error {
	id, err := GetUserIdFromParam(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}
	middlewares.Logger(ctx).WithField("user_id", id).Debug("got user_id")

	var user model.UserView
	err = middlewares.UserRepository(ctx).Transaction(func(r data.IUserRepository) error {
		user, err = getViewUser(r, id)
		return err
	})

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}
	middlewares.Logger(ctx).WithField("user", user).Debug("got user")

	return ctx.JSON(http.StatusOK, services.NewSuccessResponseWithData(user))
}

func (s *service) Subscriptions(ctx echo.Context) error {
	id, err := GetUserIdFromParam(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}
	middlewares.Logger(ctx).WithField("user_id", id).Info("got user_id")

	var subscriptions []model.UserView
	err = middlewares.UserRepository(ctx).Transaction(func(r data.IUserRepository) error {
		exist, err := r.UserExists(id)
		if err != nil {
			return errors.Wrap(err, "failed to check existence")
		}
		if !exist {
			return errors.New("user does not exist")
		}

		ids, err := r.GetSubscriptionsIds(id)
		if err != nil {
			return errors.Wrap(err, "failed to get subscription ids")
		}

		subscriptions, err = getViewUsers(r, ids...)

		return err
	})

	middlewares.Logger(ctx).WithField("subscriptions", subscriptions).Debug("got subscriptions")

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	return ctx.JSON(http.StatusOK, services.NewSuccessResponseWithData(subscriptions))
}

func (s *service) Subscribers(ctx echo.Context) error {
	id, err := GetUserIdFromParam(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}
	middlewares.Logger(ctx).WithField("user_id", id).Info("got user_id")

	var subscribers []model.UserView
	err = middlewares.UserRepository(ctx).Transaction(func(r data.IUserRepository) error {
		exist, err := r.UserExists(id)
		if err != nil {
			return errors.Wrap(err, "failed to check existence")
		}
		if !exist {
			return errors.New("user does not exist")
		}

		ids, err := r.GetSubscribersIds(id)
		if err != nil {
			return errors.Wrap(err, "failed to get subscription ids")
		}

		subscribers, err = getViewUsers(r, ids...)

		return err
	})

	middlewares.Logger(ctx).WithField("subscribers", subscribers).Debug("got subscribers")

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	return ctx.JSON(http.StatusOK, services.NewSuccessResponseWithData(subscribers))
}

func (s *service) TextSearch(ctx echo.Context) error {
	searchText := GetSearchTextFromQuery(ctx)
	middlewares.Logger(ctx).WithField("searchText", searchText).Debug("got searchText")

	var similar []model.UserView
	err := middlewares.UserRepository(ctx).Transaction(func(r data.IUserRepository) error {
		ids, err := r.FindSimilarIds(searchText)
		if err != nil {
			return errors.Wrap(err, "failed to get subscription ids")
		}

		similar, err = getViewUsers(r, ids...)

		return err
	})

	middlewares.Logger(ctx).WithField("similar users", similar).Debug("got similar users")

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	return ctx.JSON(http.StatusOK, services.NewSuccessResponseWithData(similar))
}

func (s *service) GetCurrentUser(ctx echo.Context) error {
	id := middlewares.MockedJWTUserID(ctx)

	middlewares.Logger(ctx).WithField("user_id", id).Debug("got user_id")

	var (
		user model.UserView
		err  error
	)
	err = middlewares.UserRepository(ctx).Transaction(func(r data.IUserRepository) error {
		user, err = getViewUser(r, id)
		return err
	})

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}
	middlewares.Logger(ctx).WithField("user", user).Debug("got user")

	return ctx.JSON(http.StatusOK, services.NewSuccessResponseWithData(user))
}

func (s *service) CreateUser(ctx echo.Context) error {
	user := model.CreateUser{}
	if err := ctx.Bind(&user); err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}
	user.RoleID = model.UserRole

	var viewUser model.UserView
	err := middlewares.UserRepository(ctx).Transaction(func(r data.IUserRepository) error {
		created, err := r.CreateUser(user)
		if err != nil {
			return errors.Wrap(err, "failed to create user")
		}

		viewUser, err = getViewUser(r, created.ID)

		return err
	})

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	return ctx.JSON(http.StatusCreated, services.NewSuccessResponseWithData(viewUser))
}

func (s *service) UpdateUser(ctx echo.Context) error {
	user := model.UpdateUser{}
	if err := ctx.Bind(&user); err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}
	user.ID = middlewares.MockedJWTUserID(ctx)
	if len(user.Map()) == 0 {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorStringResponse("no fields to update"))
	}

	var viewUser model.UserView
	err := middlewares.UserRepository(ctx).Transaction(func(r data.IUserRepository) error {
		updated, err := r.UpdateUser(user)

		if err != nil {
			return errors.Wrap(err, "failed to update user")
		}

		viewUser, err = getViewUser(r, updated.ID)

		return err
	})

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	return ctx.JSON(http.StatusOK, services.NewSuccessResponseWithData(viewUser))
}

func getViewUser(r data.IUserRepository, id int64) (model.UserView, error) {
	exist, err := r.UserExists(id)
	if err != nil {
		return model.UserView{}, errors.Wrap(err, "failed to check existence")
	}
	if !exist {
		return model.UserView{}, errors.New("u does not exist")
	}

	var u model.UserView
	u.User, err = r.GetUserById(id)
	if err != nil {
		return model.UserView{}, errors.Wrap(err, "failed to get u by id")
	}

	u.SubscribersNumber, err = r.GetSubscribersCount(id)
	if err != nil {
		return model.UserView{}, errors.Wrap(err, "failed to get subscribers count")
	}

	u.SubscriptionsNumber, err = r.GetSubscriptionsCount(id)
	if err != nil {
		return model.UserView{}, errors.Wrap(err, "failed to get subscriptions count")
	}

	return u, nil
}

func getViewUsers(r data.IUserRepository, ids ...int64) ([]model.UserView, error) {
	var users []model.UserView
	for _, id := range ids {
		u, err := getViewUser(r, id)
		if err != nil {
			return nil, errors.Wrap(err, fmt.Sprintf("failed to get view user with id=%d", id))
		}

		users = append(users, u)
	}

	return users, nil
}
