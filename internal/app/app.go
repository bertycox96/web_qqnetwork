package app

import (
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/pkg/errors"
	"github.com/spf13/viper"
	"gitlab.com/mpps/qqnetwork/internal/app/services"
	"gitlab.com/mpps/qqnetwork/internal/app/services/follower"
	"gitlab.com/mpps/qqnetwork/internal/app/services/post"
	"gitlab.com/mpps/qqnetwork/internal/app/services/user"
	"gitlab.com/mpps/qqnetwork/internal/app/services/wall"
	"gitlab.com/mpps/qqnetwork/internal/data/postgres"
	"gitlab.com/mpps/qqnetwork/internal/data/postgres/migrates"
)

type app struct {
	userService     services.UserService
	followerService services.FollowerService
	postService     services.PostService
	wallService     services.WallService
}

func CmdRun() error {
	if len(os.Args[1:]) != 1 {
		return errors.New("wrong command arguments")
	}

	initConfig()

	db, err := sqlx.Open("postgres", viper.GetString("DB_URL"))

	switch os.Args[1] {
	case "migrates-up":
		if err = migrates.Up(db); err != nil {
			return errors.Wrap(err, "failed to up migrates")
		}
	case "migrates-down":
		if err = migrates.Down(db); err != nil {
			return errors.Wrap(err, "failed to down migrates")
		}
	case "run-server":
		if err = runServer(db); err != nil {
			return errors.Wrap(err, "server went down with error")
		}
	default:
		return errors.New("unexpected command argument")
	}

	return nil
}

func runServer(db *sqlx.DB) error {
	repo := postgres.NewRepository(db)

	server := newApp().initRouter(repo)

	if err := server.Start(viper.GetString("LISTENER_ADDR")); err != nil {
		return errors.Wrap(err, "server went down")
	}

	return nil
}

func newApp() *app {
	return &app{
		userService:     user.NewService(),
		followerService: follower.NewService(),
		postService:     post.NewService(),
		wallService:     wall.NewService(),
	}
}
