package services

import (
	"fmt"
	"rest-api/dtos"
	"rest-api/models"
	"rest-api/repositories"
)

func CreateApiKey(user models.User) (*dtos.APIKeyDto, error) {
	// Obvious basic API KEY for learning
	// Should be a secured unique key
	key := fmt.Sprintf("%s-%s-%s", user.Username, user.FirstName, user.LastName)
	if err := repositories.CreateApiKey(&models.APIKey{ApiKey: key}); err != nil {
		return nil, err
	}
	return &dtos.APIKeyDto{APIKey: key}, nil
}

func IsKeyValid(api_key dtos.APIKeyDto) (bool, error) {
	keys, err := repositories.GetApiKeys()
	if err != nil {
		return false, err
	}
	for _, key := range *keys {
		if key.ApiKey == api_key.APIKey {
			return true, nil
		}
	}
	return false, fmt.Errorf("invalid api key")
}

func GetApiKey(user_id uint) (*dtos.APIKeyDto, error) {
	apiKey, err := repositories.GetApiKeyByID(user_id)
	if err != nil {
		return nil, fmt.Errorf("cannot retreive api key for %d", user_id)
	}
	return &dtos.APIKeyDto{APIKey: apiKey.ApiKey}, nil
}
