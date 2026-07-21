package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func HomepageHandler(writer http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writer.WriteHeader(405)
		writer.Write([]byte("Wrong method. Can only use post"))
	}

	html, err := renderHomepage()
	if err != nil {
		writer.WriteHeader(500)
		writer.Write([]byte("Error al renderizar página"))
	}

	writer.Write(html)
}

func SignUpHandler(writer http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writer.WriteHeader(405)
		writer.Write([]byte("Wrong method. Can only use post"))
	}

	html, err := renderSignUp()
	if err != nil {
		writer.WriteHeader(500)
		writer.Write([]byte("Error al renderizar página"))
	}

	writer.Write([]byte(html))
}

func signInHandler(writer http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writer.WriteHeader(405)
		writer.Write([]byte("Wrong method. Can only use post"))
	}

	html, err := renderHomepage()
	if err != nil {
		writer.WriteHeader(500)
		writer.Write([]byte("Error al renderizar página"))
	}

	writer.Write([]byte(html))
}

type CreateUserData struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func decodeHtml(data *[]byte) CreateUserData {
	decodedData := string(*data)
	const usernameStartIndex = 9
	passwordStartIndex := strings.Index(string(decodedData), "&")
	if passwordStartIndex == -1 {
		return CreateUserData{}
	}

	username := decodedData[usernameStartIndex : passwordStartIndex]
	password := decodedData[passwordStartIndex : ]

	return CreateUserData{username, password}
}

func CreateUserHandler (writer http.ResponseWriter, r *http.Request) {
	req := *r
	body, err := io.ReadAll(req.Body)
	if err != nil {
		fmt.Println("Error inesperado")
		return
	}
	fmt.Println(string(body))

	if req.Method != "POST" {
		writer.WriteHeader(405)
		writer.Write([]byte("Wrong method. Can only use POST"))
		return
	}

	if req.Body == nil || req.ContentLength == 0 {
		writer.WriteHeader(400)
		writer.Write([]byte("Request without body"))
		return
	}

	loginData := decodeHtml(&body)

	err = CreateUser(loginData)
	if err != nil {
		writer.WriteHeader(500)
		writer.Write([]byte("Error al crear usuario"))
	}
}

func HandleChatPage (writer http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writer.WriteHeader(405)
		return
	}

	html, err := renderChatroom()
	if err != nil {
		return
	}

	writer.WriteHeader(200)
	writer.Write(html)
}

// Websockets

//func HandleWebsockets (writer http.ResponseWriter, r *http.Request) {
//	connection, err := upgrader.Upgrade(writer, r, nil)
//	if err != nil {
//		fmt.Println("Error: ", err)
//		return
//	}
//	defer connection.Close()
//
//	for {
//		messageType, data, err := connection.ReadMessage()
//		if err != nil {
//			fmt.Println("Error: ", err)
//			return
//		}
//		fmt.Println("Data recibida: ", string(data))
//
//		if err := connection.WriteMessage(messageType, data); err != nil {
//			fmt.Println("Error: ", err)
//			return
//		}
//	}
//}
