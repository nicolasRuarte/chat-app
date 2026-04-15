package main

import (
	"fmt"
	"net/http"
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

// Definición de datos

type User struct {
	Id int
	Username string
	Email string
	Password string
}

func createUser () {
	sql.Open("sqlite3", "test.db")
}

func readUser() {

}

func updateUser() {

}

func deleteUser() {

}

func handler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Hola</h1>"))
}

func main () {
	http.HandleFunc("/", handler)

	fmt.Println("Servidor levantado en puerto 8080")
	http.ListenAndServe(":8080", nil)
}
