package middlewares

import (
	"github.com/labstack/echo/v4"
	"gitlab.com/mpps/qqnetwork/internal/data"
)

const (
	userRepository     = "user-repository"
	likeRepository     = "like-repository"
	followerRepository = "follower-repository"
	wallRepository     = "wall-repository"
	postRepository     = "post-repository"
)

func WithUserRepositoryContext(r data.IUserRepository) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			ctx.Set(userRepository, r)
			return next(ctx)
		}
	}
}

func UserRepository(ctx echo.Context) data.IUserRepository {
	return ctx.Get(userRepository).(data.IUserRepository)
}

func WithPostRepositoryContext(r data.IPostRepository) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			ctx.Set(postRepository, r)
			return next(ctx)
		}
	}
}

func PostRepository(ctx echo.Context) data.IPostRepository {
	return ctx.Get(postRepository).(data.IPostRepository)
}

func WithFollowerRepositoryContext(r data.IFollowerRepository) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			ctx.Set(followerRepository, r)
			return next(ctx)
		}
	}
}

func FollowerRepository(ctx echo.Context) data.IFollowerRepository {
	return ctx.Get(followerRepository).(data.IFollowerRepository)
}

func WithWallRepositoryContext(r data.IWallRepository) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			ctx.Set(wallRepository, r)
			return next(ctx)
		}
	}
}

func WallRepository(ctx echo.Context) data.IWallRepository {
	return ctx.Get(wallRepository).(data.IWallRepository)
}
