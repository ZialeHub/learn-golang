package controllers

import (
	"net/http"
	"rest-api/services"

	"github.com/labstack/echo/v5"
)

func GetUser(ctx *echo.Context) error {
	username := ctx.Param("username")
	if username == "" {
		return ctx.JSON(http.StatusBadRequest, "missing username param")
	}
	user, err := services.GetUser(username)
	if err != nil {
		return ctx.JSON(http.StatusNotFound, "user not found")
	}
	return ctx.JSON(http.StatusOK, user)
}
