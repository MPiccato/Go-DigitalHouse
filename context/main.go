package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	fmt.Println("Iniciando el proyecto context")

	ctx := context.Background() // Inicio un contexto

	ctx = context.WithValue(ctx, "user", "Martin Piccato")
	ctx = context.WithValue(ctx, "Edad", 48)        // Agrego un valor al contexto
	ctx = context.WithValue(ctx, "rol", "Director") // Agrego otro valor al contexto

	viewContext(ctx)

	ctx2, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	select {
	case <-ctx2.Done():
		fmt.Println("Contexto expirado")
		return
	default:
		fmt.Println("Contexto valido")

	}

}

func viewContext(contexto context.Context) {
	fmt.Println("Usuario: ", contexto.Value("user"))
	fmt.Printf("Edad: %d años \n", contexto.Value("Edad"))
	fmt.Println("Rol: ", contexto.Value("rol"))
}
