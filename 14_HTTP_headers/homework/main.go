package main

import (
	"fmt"
	"net/http"
)

/*
	— Описать HTTP хендлер, который из входящего запроса
	получает все хеддеры и выводит их на экран.
	— В HTTP запросе указать свой кастомный хеддер,
	в котором передаётся ваше имя.
	— Изнутри HTTP хендлера выводить приветствие по этому имени.
*/

func headerHandler(w http.ResponseWriter, r *http.Request) {
	for k, v := range r.Header {
		fmt.Println("k:", k, "-- v:", v)
	}

	msg := "Привет тебе, " + r.Header.Get("Myname")
	fmt.Println(msg)

	_, err := w.Write([]byte(msg))
	if err != nil {
		fmt.Println("fail to write HTTP response:", err)
	}
}

func main() {
	http.HandleFunc("/header", headerHandler)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error: ", err)
		return
	}

}
