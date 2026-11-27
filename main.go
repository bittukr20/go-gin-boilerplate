package main

import (
	"fmt"

	server "github.com/bittukr20/go-gin-boilerplate/app"
	"github.com/bittukr20/go-gin-boilerplate/app/config"
	"github.com/bittukr20/go-gin-boilerplate/app/db"
	"github.com/bittukr20/go-gin-boilerplate/app/logger"

	_ "time/tzdata"
)

func main() {
	config.LoadConfig()
	logger.InitLogger()
	db.GetAppDB()
	a := server.Initialize()
	logger.Log.Info(fmt.Sprintf("Server Initialized at PORT: %s", config.GetConfig().PORT))
	a.Run()

}
