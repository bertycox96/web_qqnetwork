package middlewares

import (
	"github.com/labstack/echo/v4"
)

const (
	userId = "userId"
)

func WithMockedJWTUserID(id int64) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			ctx.Set(userId, id)
			return next(ctx)
		}
	}
}

func MockedJWTUserID(ctx echo.Context) int64 {
	return ctx.Get(userId).(int64)
}
