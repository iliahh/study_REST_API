package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

var mtx = sync.Mutex{}

var money = 1000 // usd
var bank = 0

func payHandler(w http.ResponseWriter, r *http.Request) {
	/*
		header - это просто какая-то служебная информация,
		которая помогает понять какой тип  нам прислали,
		какой клиент был инициатором этого HTTP-запроса и т.д.
		можно еще делать кастомные хеддеры:
		...
		k: Myheader -- v: [Hello, world!]
		...
	*/
	for k, v := range r.Header {
		fmt.Println("k:", k, "-- v:", v)
	}

	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)

		msg := "fail to read HTTP body:" + err.Error()
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write HTTP response:", err)
		}
		return
	}

	httpRequestBodyString := string(httpRequestBody)

	paymentAmount, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		msg := "fail to convert HTTP body to integer:" + err.Error()
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write HTTP response:", err)
		}
		return
	}

	mtx.Lock()
	if money-paymentAmount >= 0 {
		money -= paymentAmount
		msg := "Оплата прошла успешно:" + strconv.Itoa(money)
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write HTTP response:", err)
		}
	}
	mtx.Unlock()
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		msg := "fail to read HTTP request body:" + err.Error()
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write HTTP response:", err)
		}
		return
	}

	httpRequestBodyString := string(httpRequestBody)

	saveAmount, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		msg := "fail to convert HTTP body to integer:" + err.Error()
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write HTTP response:", err)
		}
		return
	}

	mtx.Lock()
	if money >= saveAmount {
		money -= saveAmount
		bank += saveAmount

		msg1 := "Новое значение переменной money:" + strconv.Itoa(money)
		fmt.Println(msg1)
		_, err = w.Write([]byte(msg1))
		if err != nil {
			fmt.Println("fail to write HTTP response:", err)
		}

		msg2 := "Новое значение переменной bank:" + strconv.Itoa(bank)
		fmt.Println(msg2)
		_, err = w.Write([]byte(msg2))
		if err != nil {
			fmt.Println("fail to write HTTP response:", err)
		}
	}
	mtx.Unlock()
}

func main() {
	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/save", saveHandler)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error:", err)
	}
}
