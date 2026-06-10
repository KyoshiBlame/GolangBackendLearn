package main

import (
	"fmt"
)

type numbers interface { //моздание интерфейса в котором уже есть нужные типы
	int32 | float32
}

type Numberss[v numbers] []v //общая переменная которая может быть слайсом int/float

type Contomick int32

func (cn Contomick) IsPositiv() bool {
	return cn > 0
}

func main() {
	//intss := []int32{1, 23, 4, 5}
	//fmt.Println(sum([]int32{1, 2, 3, 4}))
	//fmt.Println(sum([]float32{4.67, 5.33, 1}))
	//fmt.Println(sum[int32](intss)) //сразу дать понять какой тип данные получит функция
	showContains()
	show("Crouly")
	show(interface{}("soso"))
	unionInterface()
}

func unionInterface() {
	var ints Numberss[int32] //нужно указывать какой тип именно мы берём
	ints = append(ints, []int32{1, 23, 4, 5}...)

	floats := Numberss[float32]{1.0, 3.4, 2.5}
	fmt.Println(ints, floats)
}

func sunUnion[V numbers](num []V) V {
	var res V
	for _, s := range num {
		res += s
	}
	return res
}

func sum[V int32 | float32](elems []V) V { //[назание тип | тип](входные) это также ограничение на использоывние типов
	var res V
	for _, n := range elems {
		res += n
	}
	return res
}

func contanies[v comparable](elem []v, search v) bool { //comparable любой тип кро мап и слайсов
	for _, el := range elem {
		if el == search {
			return true
		}
	}
	return false
}

func showContains() {
	type persone struct {
		name     string
		age      int
		Jobtitle string
	}

	ints := []int{1, 2, 3, 4, 5, 6}
	strs := []string{"p", "o", "aa", "dsd"}
	fmt.Println("int: ", contanies(ints, 0))
	fmt.Println("string: ", contanies(strs, "o"))

	people := []persone{
		{
			name:     "Andrey",
			age:      15,
			Jobtitle: "Showman",
		},
		{
			name:     "Artem",
			age:      17,
			Jobtitle: "Frontend Programmer",
		},
		{
			name:     "Roma",
			age:      18,
			Jobtitle: "Begginer Programmer",
		},
		{
			name:     "Nikita",
			age:      17,
			Jobtitle: "Gopher",
		},
	}

	fmt.Println("struct: ", contanies(people, persone{name: "Nikita", age: 17, Jobtitle: "Gopher"}))
	fmt.Println("struct2: ", contanies(people, persone{name: "Artem", age: 17}))
}

func show[t any](enties t) { //any вообше любой тип
	fmt.Println(enties)
}
