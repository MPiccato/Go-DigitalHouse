package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"project-practice/internal/user"
	"project-practice/pkg/bootstrap"
	"project-practice/pkg/handler"
)

func main() {
	server := http.NewServeMux()

	db, err := bootstrap.NewDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	logger := bootstrap.NewLogger()

	repo := user.NewRepo(db, logger)
	service := user.NewService(repo, logger)

	ctx := context.Background()

	handler.NewUserHTTPService(ctx, server, user.MakeEndpoints(ctx, service))

	fmt.Println("Server started on port 8080")
	log.Fatal(http.ListenAndServe(":8080", server))

}
