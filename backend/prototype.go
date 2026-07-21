package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

type Client struct {
	Connection *websocket.Conn
}

type Hub struct {
	ClientList []Client
	MessageHistory []Message
}

type Message struct {
	Content []byte
}

var upgrader = websocket.Upgrader{
	ReadBufferSize: 1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var hub = Hub{}

func HandleWebsockets (writer http.ResponseWriter, r *http.Request) {
	connection, err := upgrader.Upgrade(writer, r, nil)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	defer connection.Close()

	for {
		messageType, data, err := connection.ReadMessage()
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}
		fmt.Println("Data recibida: ", string(data))

		if err := connection.WriteMessage(messageType, data); err != nil {
			fmt.Println("Error: ", err)
			return
		}
	}
}

func HandleChatMessages(writer http.ResponseWriter, r *http.Request) {
	connection, err := upgrader.Upgrade(writer, r, nil)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer connection.Close()

	newClient := Client{connection}

	hub.ClientList = append(hub.ClientList, newClient)

	if len(hub.MessageHistory) != 0 {
		//  Hacer lógica de enviar historial de chat
	}

	fmt.Println("Cliente conectado")
	//fmt.Printf("%+v", connection)
	fmt.Println("Hub client list: ", hub.ClientList)

	for {
		messageType, data, err := connection.ReadMessage()
		if err != nil {
			log.Fatal(err)
			return
		}

		for i := range hub.ClientList {
			if err := hub.ClientList[i].Connection.WriteMessage(messageType, data); err != nil {
				log.Fatal("Error: ", err)
			}
		}
	}

}
