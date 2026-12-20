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
		HTTP-методы существуют разных типов:
		GET, POST, PUT, PATCH, DELETE, HEAD и OPTIONS.

		HTTP-методы в запросе нужны для разделения логики:
		- GET: получить данные;
		- POST: создать;
		- PUT/PATCH: изменить;
		- DELETE: удалить.
		* но тот же делит я могу выполнить хендлером,
		то есть всё равно не ясно для чего нужны методы.

		для кеширования и безопасности:
		- GET: может кэшироваться;
		- POST: не может кешироваться,
		потому что считается изменяющим данные.
		* бразузеры могут повторять GET, но не POST
		(например при обновлении страницы).

		Идиоматичность (так принято) REST API:
		- с помощью методов API становится читаемым,
		предсказуемым и логичным.
	*/
	if r.Method != http.MethodPatch {
		// теперь оплата пройдет только при методе патч
		// 405 - метод не поддерживается
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
	fmt.Println("HTTP method:", r.Method)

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
