package main

import (
	"fmt"
	"reflect"
)

type cola struct {
	name string
	ml   int
	sm   int
}

func main() {
	Refl()
}

func Refl() {

	bottle := cola{name: "Pepsi", ml: 200, sm: 250}
	t := reflect.TypeOf(bottle)
	fmt.Printf("name:%v | kind: %v\n", t.Name(), t.Kind())

	v := reflect.ValueOf(bottle)
	cnt := v.NumField()
	fmt.Printf("bottle value:%v | cnt: %v\n", v, cnt)

	//итерация полей структуры
	for i := 0; i < cnt; i++ {
		fld := v.Field(i)
		fmt.Printf("поле: %d: %v\n", i, fld)
	}
}
