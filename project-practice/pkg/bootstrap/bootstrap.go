package bootstrap

import (
	"log"
	"os"
	"project-practice/internal/domain"
	"project-practice/internal/user"
)

func NewLogger() *log.Logger {
	return log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)
}

func NewDB() user.DB {
	return user.DB{
		Users: []domain.User{
			{ID: 1, FirstName: "Juan", LastName: "Picatto", Email: "[EMAIL_ADDRESS]"},
			{ID: 2, FirstName: "Maria", LastName: "Lopez", Email: "[EMAIL_ADDRESS]"},
			{ID: 3, FirstName: "Pedro", LastName: "Rodriguez", Email: "[EMAIL_ADDRESS]"},
		},
		MaxUserID: 3,
	}
}
