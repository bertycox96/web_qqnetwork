package main

import (
	"gitlab.com/mpps/qqnetwork/internal/app"
)

func main() {
	if err := app.CmdRun(); err != nil {
		panic(err)
	}
}
