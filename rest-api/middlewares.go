package main

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func InitMiddlewares(e *echo.Echo) {
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.Secure())
}

func AuthenticatedMiddleware() echo.MiddlewareFunc {
	return middleware.KeyAuthWithConfig(middleware.KeyAuthConfig{
		KeyLookup: "query:api_key",
		Validator: func(c *echo.Context, key string, source middleware.ExtractorSource) (bool, error) {
			// Get API key for user and compare
			return key == "valid-key", nil
		}})
}
