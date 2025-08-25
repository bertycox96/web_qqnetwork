package follower

import (
	"strconv"

	"github.com/labstack/echo/v4"
)

func GetTargetIDFromParam(ctx echo.Context) (int64, error) {
	return strconv.ParseInt(ctx.Param("target"), 10, 64)
}
