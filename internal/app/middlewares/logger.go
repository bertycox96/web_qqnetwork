package middlewares

import (
	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

const logger = "logger"

func WithLogger() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			log := logrus.New()
			log.SetLevel(logrus.DebugLevel)
			ctx.Set(logger, log.WithFields(logrus.Fields{
				"method": ctx.Request().Method,
				"path":   ctx.Request().URL.Path,
			}))
			return next(ctx)
		}
	}
}

func Logger(ctx echo.Context) *logrus.Entry {
	return ctx.Get(logger).(*logrus.Entry)
}
