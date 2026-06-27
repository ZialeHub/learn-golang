package controllers

import (
	"net/http"
	"rest-api/dtos"
	"rest-api/services"

	"github.com/labstack/echo/v5"
)

func RegisterUser(ctx *echo.Context) error {
	var userAuth dtos.UserAuth
	if err := ctx.Bind(&userAuth); err != nil {
		return err
	}
	apiKey, err := services.RegisterUser(userAuth)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, err)
	}

	return ctx.JSON(http.StatusCreated, apiKey)
}

func LoginUser(ctx *echo.Context) error {
	var loginUser dtos.LoginUserDto
	if err := ctx.Bind(&loginUser); err != nil {
		return err
	}

	apiKey, err := services.LoginUser(loginUser)
	if err != nil {
		return ctx.JSON(http.StatusUnauthorized, "invalid credentials")
	}

	return ctx.JSON(http.StatusOK, apiKey)
}
