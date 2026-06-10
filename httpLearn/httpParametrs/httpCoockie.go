package main

import (
	"fmt"
	"net/http"
	"time"
)

func mainpage(w http.ResponseWriter, r *http.Request) {
	session, err := r.Cookie("session_id") //получаем куку
	LoggedIn := (err != http.ErrNoCookie)  //переменная для проверки её наличия

	if LoggedIn { //если она есть то привет и даём ссылку, и возможность выйти
		fmt.Fprintf(w, `<a href="/logout">logout</a>`)
		fmt.Fprintf(w, "Welcone"+session.Value)
	} else { //иначе просим залогиниться
		fmt.Fprintf(w, `<a href="login">login</a>`)
		fmt.Fprintf(w, "You need to login")
	}
}

func logpage(w http.ResponseWriter, r *http.Request) {
	expiration := time.Now().Add(10 * time.Hour)
	coockie := http.Cookie{
		Name:    "session_id",
		Value:   "Nikitosik",
		Expires: expiration, //дата протухания
	}
	http.SetCookie(w, &coockie)                //постановка куки
	http.Redirect(w, r, "/", http.StatusFound) //редирект на mainpage
}

func logout(w http.ResponseWriter, r *http.Request) {
	coockie, err := r.Cookie("session_id")
	if err == http.ErrNoCookie { //если куки и так нету то сразу редирект
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	coockie.Expires = time.Now().AddDate(0, 0, -1) //кука ставиться в прошлое время для потухания
	http.SetCookie(w, coockie)
	http.Redirect(w, r, "/", http.StatusFound)
}
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", mainpage)
	mux.HandleFunc("/login", logpage)
	mux.HandleFunc("/logout", logout)
	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}
}
