package main

import (
	"fmt"
	"net/http"
)

/*
— Напишите 3 HTTP хендлера:
1. Первый хендлер будет возвращать "Я собака и я говорю 'Гав'";
2. Второй хендлер будет возвращать "Я кошка и я говрою 'Мяу'";
3. Третий хендлер будет возвращать "Я корова и я говорю 'Мууу'";
— Каждый хендлер должен обрабатываться на своём уникальном паттерне.
— Запустите HTTP сервер и протестируйте написанные хендлеры.
*/

func handlerGav(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Я собака и я говорю 'Гав'"))
	if err != nil {
		fmt.Println("err:", err.Error())
		return
	}

	fmt.Println("handlerGav отработал успешно!")
}

func handlerMay(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Я кошка и я говорю 'Мяу'"))
	if err != nil {
		fmt.Println("err:", err.Error())
		return
	}

	fmt.Println("handlerMay отработал успешно!")
}

func handlerMuuu(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Я корова и я говорю 'Мууу'"))
	if err != nil {
		fmt.Println("err:", err.Error())
		return
	}

	fmt.Println("handlerMuuu отработал успешно!")
}

func main() {
	http.HandleFunc("/gav", handlerGav)
	http.HandleFunc("/may", handlerMay)
	http.HandleFunc("/muuu", handlerMuuu)

	fmt.Println("HTTP сервер запущен на порту 9091")
	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("err:", err.Error())
	}
}
