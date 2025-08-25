package user

import (
	"strconv"

	"github.com/labstack/echo/v4"
)

func GetUserIdFromParam(ctx echo.Context) (int64, error) {
	return strconv.ParseInt(ctx.Param("id"), 10, 64)
}

func GetSearchTextFromQuery(ctx echo.Context) string {
	return ctx.QueryParam("searchText")
}
