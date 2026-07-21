package main

import (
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

func main () {
	err := InitializeDB()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Base de datos inicializada")

	http.HandleFunc("/", HomepageHandler)
	http.HandleFunc("/user/create", CreateUserHandler)
	http.HandleFunc("/signup", SignUpHandler)
	http.HandleFunc("/signin", signInHandler)

	//Websockets
	http.HandleFunc("/ws", HandleWebsockets)
	http.HandleFunc("/chat", HandleChatPage)
	http.HandleFunc("/chat-messages", HandleChatMessages)

	fmt.Println("Servidor levantado en puerto 8080")
	http.ListenAndServe(":8080", nil)
}
