package main

import (
	"context"
	"fmt"
)

type persone struct {
	name string
	age  int
}

type vechile struct {
	name string
	cost int
}

func taker(ctx context.Context) {

}

// ctx value это мапа которой может пользоваться любая горитина в которую этот ctx прокинут
// в гайде советуют передавать отдельно типы и потом проверять их чтобы не было колизий
// ключ и значения в мапе interface{} поэтому надо скрывать его чтобы обращаться к полям структуры
// при выводе через fmt пакет сам раскроет интерфейс и посмотрит что там за структура, но это всё равно разны структуры
func main() {
	ctx := context.WithValue(context.Background(), "first", persone{"John", 20})
	ctx = context.WithValue(ctx, "second", vechile{"Jane", 200000})
	s := ctx.Value("first").(persone)
	fmt.Println(s, " ", ctx.Value("second"))
	if d, ok := ctx.Value("second").(vechile); ok { //проверка
		fmt.Println(d.cost)
	}
	v := ctx.Value("second")
	fmt.Println(v, v.(vechile)) //v - просто интерфейс который print вскроет и выведет, v.(vechile) уже вскрытый чтобы можно было обращаться к полям
}
