package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/users", UserServer)

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func UserServer(w http.ResponseWriter, r *http.Request) {
	var statusCode int
	switch r.Method {
	case http.MethodGet:
		statusCode = http.StatusOK
		w.WriteHeader(statusCode)
		fmt.Fprintf(w, `{"Método": "%s", "status": %d, "usuario": "%s", "rol": "%s"}`, "get", statusCode, "Martin Piccato", "Director General")
	case http.MethodPost:
		statusCode = http.StatusOK
		w.WriteHeader(statusCode)
		fmt.Fprintf(w, `{"Método": "%s", "status": %d, "usuario": "%s", "rol": "%s"}`, "post", statusCode, "Martin Piccato", "Director General")

	case http.MethodDelete:
		statusCode = http.StatusOK
		w.WriteHeader(statusCode)
		fmt.Fprintf(w, `{"Método": "%s", "status": %d, "usuario": "%s", "rol": "%s"}`, "delete", statusCode, "Martin Piccato", "Director General")

	default:
		statusCode = http.StatusMethodNotAllowed
		w.WriteHeader(statusCode)
		fmt.Fprintf(w, `{"Método": "%s", "status": %d, "usuario": "%s", "rol": "%s"}`, "no configurado", statusCode, "Error", "Error")
	}

}
