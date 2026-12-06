package main

import (
	"fmt"
	"io"
	"net/http"
)

/*
— Напишите программу, которая предоставляет возможность принимать пришедшие
по сети текстовые сообщения и сохранять их внутри себя.
— Мы, как клиенты, можем отправлять в эту программу на определённый эндпоинт
свои сообщения по HTTP, а программа сохранит их и выведет на экран.
— Необходимо протестировать написанную программу.
*/

var messages []string

func textHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("fail to read HTTP body:", err)
		return
	}

	httpRequestBodyString := string(httpRequestBody)

	messages = append(messages, httpRequestBodyString)

	for _, message := range messages {
		fmt.Println(message)
	}

	fmt.Println("textHandler отработал успешно!")
}

func main() {
	http.HandleFunc("/text", textHandler)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error:", err)
	}
}
