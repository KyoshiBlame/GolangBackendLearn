package main

import (
	"encoding/json"
	"fmt"
)

var jsonmap = `[
	{"id": 55, "Username": "Alex", "old": 33},
	{"Name": "Melon", "Job": "Admin", "stage": 4}
]`

func main() {
	// открытие json-а если он будет в какашке непонятного типа, но нам всё равно надо с ним работать
	sl := []byte(jsonmap)

	var user1 interface{}
	json.Unmarshal(sl, &user1)
	fmt.Printf("unpacked in empty interface: \n%v\n\n", user1)
	//-----------------------------------------------------------------------
	//преобразование его в нормальный вид чтобы отправть другому сервису
	user2 := map[string]interface{}{
		"id":       52,
		"username": "Nikita",
	}
	var user2i interface{} = user2
	res, _ := json.Marshal(user2i)
	fmt.Printf("json string map: \n %s \n", string(res))
}
