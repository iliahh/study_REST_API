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
	// берем из входящего HTTP-запроса его тело
	// и при помощи ReadAll функции пакета io вычитываем всё это тело:
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		// "http status codes"
		// status 500 - была внутренняя ошибка сервера
		w.WriteHeader(http.StatusInternalServerError)

		msg := "fail to read HTTP body:" + err.Error()
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to write HTTP response:", err)
		}
		return
	}

	// преобразуем полученныq по сети слайс байт []byte в строку string
	httpRequestBodyString := string(httpRequestBody)

	// передаем строку, и она будет преобразована в какое-то число,
	// иначе будет выдана ошибка:
	paymentAmount, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		// status 400 - пользователь совершил некорректный HTTP-запрос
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
		money -= paymentAmount // Itoa - перевод в строку, Atoi - перевод в инт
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
