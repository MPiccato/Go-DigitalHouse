package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type User struct {
	ID        uint64 `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

var usuario []User

// Al iniciar el sistema harcodea el primer usuario
func init() {

	usuario = []User{
		{ID: 1,
			FirstName: "Martin",
			LastName:  "Piccato",
			Email:     "[EMAIL_ADDRESS]"},
		{
			ID:        2,
			FirstName: "Lautaro",
			LastName:  "Piccato",
			Email:     "[EMAIL_ADDRESS]"},
	}

}

func main() {

	http.HandleFunc("/users", UserServer)

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func UserServer(w http.ResponseWriter, r *http.Request) {
	var statusCode int
	switch r.Method {
	case http.MethodGet:
		GetAllUser(w)
	case http.MethodPost:
		decode := json.NewDecoder(r.Body)
		var newUser User
		if err := decode.Decode(&newUser); err != nil {
			MsgResponse(w, http.StatusBadRequest, err.Error())
			return
		}
		PostUser(w, newUser)
	case http.MethodDelete:
		statusCode = http.StatusOK
		w.WriteHeader(statusCode)
		fmt.Fprintf(w, `{"Método": "%s", "status": %d, "usuario": "%s", "rol": "%s"}`, "delete", statusCode, "Martin Piccato", "Director General")

	default:
		InvalidMethod(w)
	}

}

func GetAllUser(w http.ResponseWriter) {
	DataResponse(w, http.StatusOK, usuario)

}

func PostUser(w http.ResponseWriter, data interface{}) {
	user := data.(User)
	user.ID = uint64(len(usuario) + 1)
	usuario = append(usuario, user)
	DataResponse(w, http.StatusOK, user)

}

func InvalidMethod(w http.ResponseWriter) {
	statusCode := http.StatusMethodNotAllowed
	w.WriteHeader(statusCode)
	fmt.Fprintf(w, `{"message": "Method doesn't exist", "status": %d}`, statusCode)
}

func MsgResponse(w http.ResponseWriter, statusCode int, message string) {
	w.WriteHeader(statusCode)
	fmt.Fprintf(w, `{"message": "%s"}`, message)
}

func DataResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	value, err := json.Marshal(data)
	if err != nil {
		MsgResponse(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(statusCode)
	fmt.Fprintf(w, `{"Status": %d, "data": %s}`, statusCode, value)

}
