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
— Мы модифицируем программу из второго домашнего задания 16-й темы.
— Каждому хендлеру необходимо задать HTTP метод, который этот хендлер будет обрабатывать:
	1. Хендлер для сохранения новых сообщений должен иметь HTTP метод "POST".
	2. Хендлер для удаления уже имеющихся сообщения должен иметь HTTP метод "DELETE".
	3. Хендлер для получения списка всех имеющихся сообщения должен иметь HTTP метод "GET".
— В случае, если HTTP клиент вызывает хендлер, выбирая неверный HTTP метод,
в теле ответа необходимо вернуть сообщение об ошибке,
а статус код в ответе должен быть 405 Method Not Allowed.
*/

var mtx = sync.Mutex{}
var messages = make(map[int]string)

func idresponseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed) // 405 - метод не поддерживается
		w.Write([]byte("Выбранный метод не поддерживается!\n"))
		return
	} else {
		fmt.Printf("HTTP-метод %s подтверждён!\n", r.Method)
	}

	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError) // 500 - внутренняя ошибка сервера

		msg := "Не удалось прочитать тело HTTP-запроса: " + err.Error()
		fmt.Println(msg)

		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("Не удалось записать HTTP-ответ:", err)
		}
		return
	}

	mtx.Lock()
	defer mtx.Unlock()
	idrespAmount, err := strconv.Atoi(strings.TrimSpace(string(httpRequestBody)))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest) // 400 - пользователь совершил некорректный запрос

		msg := "Не удалось преобразовать тело запроса в число: " + err.Error()
		fmt.Println(msg)

		_, err := w.Write([]byte(msg))
		if err != nil {
			fmt.Println("Не удалось записать HTTP-ответ: ", err)
		}
		return
	}

	message, exists := messages[idrespAmount]
	if !exists {
		http.Error(w, "Сообщения с таким ID не существует!", http.StatusNotFound)
		return
	}

	if _, err := fmt.Fprintf(w, "ID %d: %s\n", idrespAmount, message); err != nil {
		fmt.Println("Ошибка записи HTTP-ответа:", err)
		return
	}
}

func responseHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed) // 405 - метод не поддерживается
		w.Write([]byte("Выбранный метод не поддерживается!\n"))
		return
	} else {
		fmt.Printf("HTTP-метод %s подтверждён!\n", r.Method)
	}

	mtx.Lock()
	defer mtx.Unlock()

	for id, message := range messages {
		if _, err := fmt.Fprintf(w, "ID %d: %s\n", id, message); err != nil {
			fmt.Println("Ошибка записи HTTP-ответа:", err)
			return
		}
	}
}

func textHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed) // 405 - метод не поддерживается
		w.Write([]byte("Выбранный метод не поддерживается!\n"))
		return
	} else {
		fmt.Printf("HTTP-метод %s подтверждён!\n", r.Method)
	}

	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("Ошибка чтения HTTP-тела:", err)
		return
	}

	httpRequestBodyString := string(httpRequestBody)

	mtx.Lock()
	id := rand.Intn(9000) + 1000

	messages[id] = httpRequestBodyString

	fmt.Printf("Добавлено сообщение %q с ID %d\n", messages[id], id)

	fmt.Println("Сохранённые сообщения:", messages)
	mtx.Unlock()

	fmt.Println("--------------------------")
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed) // 405 - метод не поддерживается
		w.Write([]byte("Выбранный метод не поддерживается!\n"))
		return
	} else {
		fmt.Printf("HTTP-метод %s подтверждён!\n", r.Method)
	}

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

	fmt.Println("Сохранённые сообщения:", messages)

	fmt.Println("--------------------------")
}

func main() {
	http.HandleFunc("/text", textHandler)
	http.HandleFunc("/delete", deleteHandler)
	http.HandleFunc("/allmess", responseHandler)
	http.HandleFunc("/id", idresponseHandler)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Ошибка HTTP-сервера:", err)
	}
}
