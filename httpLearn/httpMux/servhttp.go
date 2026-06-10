package main

import (
	. "fmt"
	"net/http"
)

func RunServers(add string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/",
		func(w http.ResponseWriter, r *http.Request) {
			Fprint(w, "Hello, %v", add, "from: %v", r.URL)
		})

	servs := http.Server{ //настрока параметров сервера
		Addr:    add,
		Handler: mux,
	}
	Println("Starting server in ", add)
	servs.ListenAndServe()
}

func main() {
	go RunServers(":8080")
	RunServers(":8081")
}
