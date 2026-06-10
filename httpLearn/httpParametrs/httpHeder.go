package main

import (
	"fmt"
	"net/http"
)

func headerhtp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("RequestID", "d1jsg2k3rjgms")
	fmt.Fprintf(w, "Your browser is %v\n", r.UserAgent())
	fmt.Fprintf(w, "You accept %v", r.Header.Get("Accept"))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", headerhtp)
	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}
}
