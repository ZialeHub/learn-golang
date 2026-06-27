package services

import (
	"fmt"
	"rest-api/dtos"
	"rest-api/models"
	"rest-api/repositories"

	"golang.org/x/crypto/bcrypt"
)

func RegisterUser(userAuth dtos.UserAuth) (*dtos.APIKeyDto, error) {

	if userAuth.Password != userAuth.ConfirmPassword {
		return nil, fmt.Errorf("password not matching")
	}

	password, err := bcrypt.GenerateFromPassword([]byte(userAuth.Password), 16)
	if err != nil {
		return nil, fmt.Errorf("contact an admin")
	}

	user := models.User{
		Username:  userAuth.Username,
		FirstName: userAuth.FirstName,
		LastName:  userAuth.LastName,
		Password:  string(password),
	}
	if err := repositories.CreateUser(user); err != nil {
		return nil, fmt.Errorf("contact an admin")
	}
	apiKey, err := CreateApiKey(user)
	if err != nil {
		return nil, fmt.Errorf("contact an admin")
	}

	return apiKey, nil
}

func LoginUser(loginUser dtos.LoginUserDto) (*dtos.APIKeyDto, error) {
	user, err := repositories.GetUser(loginUser.Username)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginUser.Password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	apiKey, err := GetApiKey(user.ID)
	if err != nil {
		return nil, fmt.Errorf("contact an admin")
	}
	return apiKey, nil
}

func GetUser(username string) (*dtos.UserDto, error) {
	user, err := repositories.GetUser(username)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	ret := dtos.UserDto{Username: user.Username, FirstName: user.FirstName, LastName: user.LastName}

	return &ret, nil
}
