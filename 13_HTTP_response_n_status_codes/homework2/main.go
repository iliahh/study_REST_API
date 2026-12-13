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
— Мы модифицируем программу из второго домашнего задания 15-й темы.
— Помимо добавления и удаления сообщений, необоходимо реализовать хендлер,
на который можно сделать запрос, и в HTTP ответе получить список всех
имеющихся на данных момент сообщений.
— Также необходимо реализовать хендлер, который в теле запроса принимает ID сообщения,
а в теле ответа отдаёт текст сообщения, которому принадлежит переданный ID.
Если сообщения с переданным ID нет, в HTTP тело ответа необходимо положить
информацию об ошибке, в HTTP статус код необходимо положить 404 Not Found.
*/

var mtx = sync.Mutex{}
var messages = make(map[int]string)

func idresponseHandler(w http.ResponseWriter, r *http.Request) {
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
	http.HandleFunc("/allmess", responseHandler)
	http.HandleFunc("/id", idresponseHandler)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("Ошибка HTTP-сервера:", err)
	}
}
