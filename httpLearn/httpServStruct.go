package main

import (
	"fmt"
	"net/http"
)

type User struct {
	Name string
}

func (u *User) ServeHTTP(w http.ResponseWriter, r *http.Request) { //метод для hhtp ServeHTTP это коснт название
	fmt.Fprintf(w, "name: %s", u.Name, "URL: %v", r.URL)
}

func main() {
	ServUser := &User{Name: "Alex"}
	http.Handle("/alwx/rosh/ho", ServUser)
	// как я понял если структура реализует нужные методы, то ручка подхватывает её
	ServUser2 := &User{Name: "Romka"}
	http.Handle("/Romka", ServUser2)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}
