package models

import (
	"errors"
)

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

var users = make(map[string]User)

func SaveUser(user *User) error {
	if _, exists := users[user.Email]; exists {
		return errors.New("user already exists")
	}
	users[user.Email] = *user
	return nil
}

func GetUserByEmail(email string) (User, error) {
	user, exists := users[email]
	if !exists {
		return User{}, errors.New("user not found")
	}
	return user, nil
}
=== COMMANDS ===
mkdir -p controllers models middlewares
echo 'module example.com/project' > go.mod
echo 'PORT=8080' > .env.example
go mod init example.com/project
go get github.com/gorilla/mux
go get github.com/joho/godotenv
go get github.com/dgrijalva/jwt-go
go get golang.org/x/crypto/bcrypt
go run main.go