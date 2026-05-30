package main

import "net/http"

func createUserHandler (writer http.ResponseWriter, req *http.Request) {
	writer.Write([]byte("Creando usuario"))
}
