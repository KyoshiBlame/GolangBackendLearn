package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID       int
	Username string
	Phone    string // если поле будет с маленькой буквы то его не получиться распаковать
}

var jsnStr = `{"id": 42, "username": "nikita", "phone": "123322"}` //то как выглядит json

func main() {
	data := []byte(jsnStr) //распаковщик работает со слайсом байт => преобразуем

	u := &User{}
	json.Unmarshal(data, u) //перая переменная - слайс байт json. вторая - куда запистаь его
	fmt.Printf("struct:\n\t%v\n\n", u)

	u.ID = 52
	res, err := json.Marshal(u) // запаковка json-а
	if err != nil {
		panic(err)
	}
	fmt.Printf("json string:\n\t%s\n", string(res))
}
