package controllers

import (
	"net/http"
	"rest-api/services"

	"github.com/labstack/echo/v5"
)

func GetWeather(ctx *echo.Context) error {
	city := ctx.QueryParam("city")

	weather, err := services.GetWeather(city)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, "weather not found")
	}

	return ctx.JSON(http.StatusOK, weather)
}
