package user

import "time"

type User struct {
	ID 	 	   string 	 `json:"id"`
	Name 	   string 	 `json:"name"`
	Username   string 	 `json:"username"`
	Email 	   string 	 `json:"email"`
	Password   string 	 `json:"password"`
	Role 	   string 	 `json:"role"`
	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}

type ApiUser struct {
	Username string `json:"username"`
	ApiKey 	 string	`json:"apiKey"`
}