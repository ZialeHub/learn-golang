package models

type APIKey struct {
	UserID uint   `json:"user_id"`
	ApiKey string `json:"api_key"`
}
