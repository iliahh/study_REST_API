package main

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

/*
— Мы модифицируем программу из предыдущего задания.
— Отныне каждое пришедшее сообщение маркируется уникальным
случайно-сгенерированным ID'шников.
— Наша программа, помимо возможности сохранять сообщения,
теперь предоставляет возможость удалять сообщения по их ID.
— То есть линия взаимодействия клиента с программой такова:
1. Клиент отправляет по HTTP нам несколько сообщений, текст сообщения
передаётся в теле запроса.
Мы каждому пришедшему сообщению генерируем случайный ID, после чего сохраняем.
2. Клиент может отправить HTTP запрос на удаление сообщения,
ID удаляемого сообщения передаётся в теле запроса.
3. Каждый раз мы выводим информацию о том, какое сообщение добавлено или удалено,
а так же информацию о том, какие вообще сообщения у нас сохранены, в консоль.
*/

var mtx = sync.Mutex{}
var messages = make(map[int]string)

func textHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Ошибка чтения HTTP-тела:", err)
		return
	}

	httpRequestBodyString := string(httpRequestBody)

	mtx.Lock()
	// генерируем уникальный id'шник
	id := rand.Intn(9000) + 1000

	messages[id] = httpRequestBodyString

	// выводим текст и маркируем id'шником
	fmt.Printf("Добавлено сообщение %q с ID %d\n", messages[id], id)

	// какие вообще сообщения у нас сохранены
	fmt.Println("Сохранённые сообщения:", messages)
	mtx.Unlock()

	fmt.Println("--------------------------")
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Ошибка чтения HTTP-тела:", err)
		return
	}

	mtx.Lock()
	defer mtx.Unlock()
	id, err := strconv.Atoi(strings.TrimSpace(string(httpRequestBody)))
	if err != nil {
		fmt.Println("ID должен быть числом:", err)
		return
	}

	message, exists := messages[id]
	if !exists {
		http.Error(w, "Сообщения с таким ID не существует!", http.StatusNotFound)
		return
	}

	delete(messages, id)
	fmt.Printf("Удалено сообщение %q с ID %d\n", message, id)

	// какие вообще сообщения у нас сохранены
	fmt.Println("Сохранённые сообщения:", messages)

	fmt.Println("--------------------------")
}

func main() {
	http.HandleFunc("/text", textHandler)
	http.HandleFunc("/delete", deleteHandler)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Ошибка HTTP-сервера:", err)
	}
}
