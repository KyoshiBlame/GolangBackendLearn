package main

import (
	"fmt"
	"net/http"
	"time"
)

func HandleFc(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, from :  %v", r.URL.String())
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", HandleFc)

	server := http.Server{ //настройка параметров сервера
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: time.Second * 10,
		WriteTimeout:      time.Second * 10,
	}
	server.ListenAndServe()
}
