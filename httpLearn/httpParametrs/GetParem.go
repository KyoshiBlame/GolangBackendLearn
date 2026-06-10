package main

import (
	"fmt"
	"net/http"
)

func HandleStick(w http.ResponseWriter, r *http.Request) {
	//первый способ получения get-запроса
	MyParam := r.URL.Query().Get("param")
	if MyParam != "" {
		fmt.Fprintf(w, MyParam+"\n")
	}
	//второй способ получения get-запроса
	key := r.FormValue("key")
	if key != "" {
		w.Write([]byte(key))
	}
}

//ВИД GET-ЗАПРОСА: LOCALHOST:8080/?PARAM=14&KEY=555

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", HandleStick)
	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}
}
