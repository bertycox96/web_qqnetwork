package follower

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"gitlab.com/mpps/qqnetwork/internal/app/middlewares"
	"gitlab.com/mpps/qqnetwork/internal/app/services"
	"gitlab.com/mpps/qqnetwork/internal/model"
)

func NewService() services.FollowerService {
	return &service{}
}

type service struct {
}

func (s *service) Subscribe(ctx echo.Context) error {
	var err error
	follower := model.Follower{}

	follower.TargetID, err = GetTargetIDFromParam(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}

	follower.SourceID = middlewares.MockedJWTUserID(ctx)
	err = middlewares.FollowerRepository(ctx).Subscribe(follower)

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	return ctx.JSON(http.StatusOK, services.NewSuccessResponseWithEmptyData())
}

func (s *service) Unsubscribe(ctx echo.Context) error {
	var err error
	follower := model.Follower{}

	follower.TargetID, err = GetTargetIDFromParam(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, services.NewErrorResponse(err))
	}

	follower.SourceID = middlewares.MockedJWTUserID(ctx)
	err = middlewares.FollowerRepository(ctx).Unsubscribe(follower)

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, services.NewErrorResponse(err))
	}

	return ctx.JSON(http.StatusOK, services.NewSuccessResponseWithEmptyData())
}
