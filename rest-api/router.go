package main

import (
	"rest-api/controllers"

	"github.com/labstack/echo/v5"
)

func InitRouter(e *echo.Echo) {
	authRouter(e)
	usersRouter(e)
	weatherRouter(e)
}

func authRouter(e *echo.Echo) {
	authRoutes := e.Group("/auth")
	authRoutes.POST("/register", controllers.RegisterUser)
	authRoutes.POST("/login", controllers.LoginUser)
}

func usersRouter(e *echo.Echo) {
	usersRoutes := e.Group("/users", AuthenticatedMiddleware())
	usersRoutes.GET("/:username", controllers.GetUser)
}

func weatherRouter(e *echo.Echo) {
	usersRoutes := e.Group("/weather", AuthenticatedMiddleware())
	usersRoutes.GET("/", controllers.GetWeather)
}
