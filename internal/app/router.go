package app

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gitlab.com/mpps/qqnetwork/internal/app/middlewares"
	"gitlab.com/mpps/qqnetwork/internal/data"
)

func (a *app) initRouter(repo data.IRepository) *echo.Echo {
	e := echo.New()

	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middlewares.WithLogger())
	e.Use(middlewares.WithMockedJWTUserID(1))

	user := e.Group("/user", middlewares.WithUserRepositoryContext(repo.IUserRepository))
	{
		user.GET("/:id", a.userService.GetUserById)
		user.GET("/:id/subscriptions", a.userService.Subscriptions)
		user.GET("/:id/subscribers", a.userService.Subscribers)
		user.GET("", a.userService.TextSearch)
		user.GET("/current", a.userService.GetCurrentUser)
		user.POST("", a.userService.CreateUser)
		user.PATCH("", a.userService.UpdateUser)
	}

	post := e.Group("/post", middlewares.WithPostRepositoryContext(repo.IPostRepository))
	{
		post.GET("", a.postService.GetAllPosts)
		post.POST("", a.postService.CreatePost)
		post.PATCH("/:id", a.postService.UpdatePost)
		post.DELETE("/:id", a.postService.DeletePost)
	}

	follower := e.Group("/follower", middlewares.WithFollowerRepositoryContext(repo.IFollowerRepository))
	{
		follower.POST("/:target", a.followerService.Subscribe)
		follower.DELETE("/:target", a.followerService.Unsubscribe)
	}

	wall := e.Group("/wall", middlewares.WithWallRepositoryContext(repo.IWallRepository))
	{
		wall.GET("/:id", a.wallService.GetWall)
	}

	return e
}
