package main

import (
	"fmt"
	"math/rand"
	"net/http"
)

/*
— реализуйте HTTP хендлер, который в ответе возвращает какую-нибудь
одну случайную заранее заготовленную фразу.
— запустите HTTP сервер и протестируйте написанный HTTP хендлер.
*/

/*
func handlerPrice(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Кило огурцов - 100 рублей, помидоры - 200 рублей, морковь - 50 рублей"))
	if err != nil {
		fmt.Println("err:", err.Error())
		return
	}

	fmt.Println("handlerPrice отработал успешно!")
}

func handlerNews(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("В Нижний Новгород скоро придут морозы! Температура упадёт до -32 градусов!"))
	if err != nil {
		fmt.Println("err:", err.Error())
		return
	}

	fmt.Println("handlerNews отработал успешно!")
}
*/

func handlerRand(w http.ResponseWriter, r *http.Request) {
	randPhrase := []string{
		"В Нижний Новгород скоро придут морозы! Температура упадёт до -32 градусов!",
		"Кило огурцов - 100 рублей, помидоры - 200 рублей, морковь - 50 рублей",
		"Семён кушает вкусную еду и хрумкает кошачьи вкусняшки!",
	}

	phrase := randPhrase[rand.Intn(len(randPhrase))]

	_, err := w.Write([]byte(phrase))
	if err != nil {
		fmt.Println("err:", err.Error())
		return
	}

	fmt.Println("handlerRand отработал успешно!")
}

func main() {
	// http.HandleFunc("/price", handlerPrice)
	// http.HandleFunc("/news", handlerNews)
	http.HandleFunc("/rand", handlerRand)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("err:", err.Error())
	}
}
