package apikey

import (
	"time"

	"github.com/google/uuid"
)

type ApiKey struct {
	ID 	 	   string 	 `json:"id"`
	User   	   string 	 `json:"user"`
	ApiKey 	   uuid.UUID `json:"apiKey"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
	Expires_at time.Time `json:"expires_at"`
}

type ApiKeyFormatted struct {
	ID 	 	   string 	 `json:"id"`
	Username   string	 `json:"username"`
	ApiKey 	   string	 `json:"apiKey"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
	Expires_at time.Time `json:"expires_at"`
}