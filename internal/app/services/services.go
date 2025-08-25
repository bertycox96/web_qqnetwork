package services

import "github.com/labstack/echo/v4"

type UserService interface {
	GetUserById(echo.Context) error
	Subscriptions(echo.Context) error
	Subscribers(echo.Context) error
	TextSearch(echo.Context) error
	GetCurrentUser(echo.Context) error
	CreateUser(echo.Context) error
	UpdateUser(echo.Context) error
}

type PostService interface {
	GetAllPosts(echo.Context) error
	CreatePost(echo.Context) error
	UpdatePost(echo.Context) error
	DeletePost(echo.Context) error
}

type WallService interface {
	GetWall(ctx echo.Context) error
}

type FollowerService interface {
	Subscribe(ctx echo.Context) error
	Unsubscribe(ctx echo.Context) error
}
