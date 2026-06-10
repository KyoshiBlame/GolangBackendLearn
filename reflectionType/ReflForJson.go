package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type persone struct {
	name  string `json:"name"`
	age   int    `json:"age"`
	email string `json:"email"`
}

func MarshReflJson(s interface{}) ([]byte, error) {
	v := reflect.TypeOf(s)
	if v.Kind() != reflect.Struct {
		fmt.Println("This is not structure")
		return []byte{}, nil
	}
	return json.Marshal(s)
}

func main() {
	us := persone{name: "Joe", email: "joe@mail.ru", age: 24}
	buffik := make([]byte, 1024)
	ss, err := MarshReflJson(us)
	if err != nil {
		panic(err)
	}
	err = json.Unmarshal(ss, &buffik)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(buffik))
}
