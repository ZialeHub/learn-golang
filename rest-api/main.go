package main

import (
	"rest-api/repositories"

	"github.com/labstack/echo/v5"
)

func main() {
	e := echo.New()

	InitMiddlewares(e)
	InitRouter(e)
	if err := repositories.InitGorm(); err != nil {
		e.Logger.Error("failed to connect db", "error", err)
		return
	}

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
