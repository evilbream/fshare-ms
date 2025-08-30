package domain

import "time"

type User struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Email     string `json:"email"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

func NewUser(username, password, email string) User {
	return User{
		Username:  username,
		Password:  password,
		Email:     email,
		CreatedAt: time.Now().Unix(),
	}
}
