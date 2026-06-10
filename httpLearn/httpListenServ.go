package main

import "net/http"

func Handler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, Dorness"))
}

func main() {
	http.HandleFunc("/", Handler) //для всех страниц

	http.HandleFunc("/page", //для страницы page
		func(writer http.ResponseWriter, request *http.Request) {
			writer.Write([]byte("This is page"))
		},
	)

	http.HandleFunc("/page/", //для всех страниц у которых коревая page
		func(writer http.ResponseWriter, request *http.Request) {
			writer.Write([]byte("Hello, this page/"))
		})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}
