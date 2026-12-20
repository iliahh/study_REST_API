package main

import (
	"fmt"
	"net/http"
)

/*
— Опишите любой простой хендлер, который бы обрабатывал запросы только
на определённом HTTP методе (метод выберите самостоятельно, выбор случаен)
— Если клиент делает запрос с неверно выбранным HTTP методом, необходимо
вывести в консоль сообщение об ошибке, а статус код должен быть 405 Method Not Allowed.
— Если клиент делает запрос с верно выбранным HTTP методом, то необходимо вывести
в консоль информацию о том, что HTTP хендлер отработал успешно.
*/

func methodHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed) // 405 - метод не поддерживается
		fmt.Println("HTTP-хендлер выбран неверно!")
	} else {
		fmt.Printf("HTTP-хендлер с HTTP-методом %s отработал успешно!", r.Method)
	}
}

func main() {
	http.HandleFunc("/method", methodHandler)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error:", err)
	}
}
