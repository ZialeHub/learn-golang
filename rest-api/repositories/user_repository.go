package repositories

import (
	"fmt"
	"rest-api/models"
)

func CreateUser(user models.User) error {
	return nil
}

func GetUser(username string) (*models.User, error) {
	return nil, fmt.Errorf("not found")
}
