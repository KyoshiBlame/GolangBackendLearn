package main

import (
	"log"
	"todoRestApi/myHttp"
	"todoRestApi/todo"
)

func main() {
	todoLst := todo.NewList()

	handlers := myHttp.NewHTTPHandlers(todoLst)

	server := myHttp.NewHTTPServer(handlers)

	if err := server.StartServer(); err != nil {
		log.Fatal(err)
	}

}
