package main

import (
	"encoding/json"
	"fmt"
)

// теги
type User2 struct {
	ID       int `json:"user_id, string"` //меняет название ключа
	Username string
	Address  string `json:",omitempty"` //если поле пустое или ввод поумолчанию, то ничего не выведет
	Company  string `json:"-"`          //никогда не выводит
}

func main() {
	u := &User2{
		ID:       52,
		Username: "Nikitak",
		Address:  "",
		Company:  "main@ru",
	}
	res, _ := json.Marshal(u)
	fmt.Printf("json string: %s\n", string(res))
}
