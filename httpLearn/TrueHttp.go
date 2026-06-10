package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type Payment struct {
	Description string  `json:"description"`
	USD         float64 `json:"usd"`
	FullName    string  `json:"full_name"`
	Address     string  `json:"address"`
}

type httpResponse struct {
	Money          float64
	PaymentHistory []Payment
}

func PaymentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	payload := Payment{}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	//reqquest, err := io.ReadAll(r.Body)
	//if err != nil {
	//	w.WriteHeader(http.StatusBadRequest)
	//	return
	//}

	//if err := json.Unmarshal(reqquest, &payload); err != nil {
	//	w.WriteHeader(http.StatusBadRequest)
	//	return
	//}

	mu.Lock()
	if payload.USD <= money {
		money -= payload.USD
		paymentHistory = append(paymentHistory, payload)

		response := httpResponse{
			Money:          money,
			PaymentHistory: paymentHistory,
		}

		b, err := json.MarshalIndent(response, "", "	")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(b); err != nil {
			return
		}
		w.Write([]byte("Операция успешна"))
		fmt.Println("УСпешно, списано:%v осталось: %v\n", payload.USD, money)
	} else {
		w.WriteHeader(http.StatusPaymentRequired)
		return
	}
	mu.Unlock()

}

//localhost:8080/query?foo=x&goo=y
func QueryHttpTest(w http.ResponseWriter, r *http.Request) {
	foo := r.URL.Query().Get("foo")
	boo := r.URL.Query().Get("boo")
	fmt.Println("foo:", foo, "boo: ", boo)
}

var money float64
var mu = &sync.Mutex{}
var paymentHistory = []Payment{}

func main() {
	money = 10000

	http.HandleFunc("/pay", PaymentHandler)
	http.HandleFunc("/query", QueryHttpTest)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println(err)
	}
}
