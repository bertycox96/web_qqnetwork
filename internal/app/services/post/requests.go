package post

import (
	"strconv"

	"github.com/labstack/echo/v4"
)

func GetUserIDFromQuery(ctx echo.Context) (int64, error) {
	return strconv.ParseInt(ctx.QueryParam("userId"), 10, 64)
}

func GetPostIDFromParam(ctx echo.Context) (int64, error) {
	return strconv.ParseInt(ctx.Param("id"), 10, 64)
}
