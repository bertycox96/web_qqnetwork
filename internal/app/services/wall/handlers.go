package wall

import (
	"github.com/labstack/echo/v4"
	"gitlab.com/mpps/qqnetwork/internal/app/services"
)

func NewService() services.WallService {
	return &service{}
}

type service struct {
}

func (s *service) GetWall(ctx echo.Context) error {
	return nil
}
