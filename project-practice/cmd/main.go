package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"project-practice/internal/domain"
	"project-practice/internal/user"
)

func main() {
	server := http.NewServeMux()

	db := user.DB{
		Users: []domain.User{
			{ID: 1, FirstName: "Juan", LastName: "Picatto", Email: "[EMAIL_ADDRESS]"},
			{ID: 2, FirstName: "Maria", LastName: "Lopez", Email: "[EMAIL_ADDRESS]"},
			{ID: 3, FirstName: "Pedro", LastName: "Rodriguez", Email: "[EMAIL_ADDRESS]"},
		},
		MaxUserID: 3,
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lshortfile)

	repo := user.NewRepo(db, logger)
	service := user.NewService(repo, logger)

	ctx := context.Background()

	server.HandleFunc("/users", user.MakeEndpoints(ctx, service))
	fmt.Println("Server started on port 8080")
	log.Fatal(http.ListenAndServe(":8080", server))

}
