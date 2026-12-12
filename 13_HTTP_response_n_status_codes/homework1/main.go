package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
)

/*
— Опишите HTTP хендлер, который в зависимости от цифры, переданной в HTTP запросе,
будет отдавать различные HTTP ответы и различные статус-коды
*/

func statusHandler(w http.ResponseWriter, r *http.Request) {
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

	// httpRequestBodyString := string(httpRequestBody)
	// statusAmount, err := strconv.Atoi(httpRequestBodyString)
	statusAmount, err := strconv.Atoi(string(httpRequestBody))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest) // 400 - пользователь совершил некорректный запрос

		msg := "Не удалось преобразовать тело запроса в число (тело запроса не является числом): " + err.Error()
		fmt.Println(msg)

		_, err := w.Write([]byte(msg))
		if err != nil {
			fmt.Println("Не удалось записать HTTP-ответ: ", err)
		}
		return
	}

	switch statusAmount {
	case 1:
		w.WriteHeader(http.StatusCreated) // 201 - ресурс создан

		msg := "Ресурс создан"
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("Не удалось записать HTTP-ответ:", err)
		}
		return
	case 2:
		w.WriteHeader(http.StatusMovedPermanently) // 301 - ресурс перенесён навсегда

		msg := "Ресурс перенесён навсегда"
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("Не удалось записать HTTP-ответ:", err)
		}
		return
	case 3:
		w.WriteHeader(http.StatusNotFound) // 404 - ресурс не найден

		msg := "Ресурс не найден"
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("Не удалось записать HTTP-ответ:", err)
		}
		return
	default:
		w.WriteHeader(http.StatusBadRequest) // 400 - пользователь совершил некорректный запрос

		msg := "Пользователь совершил некорректный HTTP-запрос (число не соответствует заданному перечню значений): "
		fmt.Println(msg)
		_, err = w.Write([]byte(msg))
		if err != nil {
			fmt.Println("Не удалось записать HTTP-ответ:", err)
		}
		return
	}
}

func main() {
	http.HandleFunc("/status", statusHandler)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error:", err)
	}
}
