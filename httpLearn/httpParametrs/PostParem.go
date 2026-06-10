package main

import (
	"fmt"
	"net/http"
)

var Login = []byte(`
<html>
	<body>
    <form action="/" method="post">
        Login: <input type="text" name="login"><br>
        Password: <input type="password" name="password"><br>
        <input type="submit" value="Login">
    </form>
	</body>
</html>
`)

func HandSt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { //если мы пришли не через пост то рисуется форма логина
		w.Write(Login)
		return
	}
	//можно распарсить самому данные
	r.ParseForm()
	dint := r.Form["login"][0]
	fmt.Fprintf(w, "you enter login: %v", dint+"\n")
	//а можно так
	inputLog := r.FormValue("login")
	fmt.Fprintf(w, "you enter login: %v", inputLog)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", HandSt)
	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}
}
