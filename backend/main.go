package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

// Definición de datos

type User struct {
	Id int
	Username string
	Email string
	Password string
}

func InitializeDB () (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "test.db")
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS User (
		id INT PRIMARY KEY,
		username TEXT,
		email TEXT,
		password TEXT
	);
	`)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func handler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Hola</h1>"))
}

func main () {
	_, err := InitializeDB()
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", handler)
	http.HandleFunc("/user/create", createUserHandler)

	http.ListenAndServe(":8080", nil)

	fmt.Println("Servidor levantado en puerto 8080")
}
