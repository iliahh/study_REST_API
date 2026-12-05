package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

var mtx = sync.Mutex{}

// var money = atomic.Int64{} // usd
// var bank = atomic.Int64{}  // usd
var money = 100 // usd
var bank = 0

func payHandler(w http.ResponseWriter, r *http.Request) {
	// []byte - много 01010101010... значений
	// byte == 10101010 [8bit]
	// bit = 0 or 1

	// берем из входящего HTTP-запроса его тело
	// и при помощи ReadAll функции пакета io вычитываем всё это тело:
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		// выводить текст ошибки через метод .Error() излишне,
		// потому что fmt.Println сделает это за нас
		fmt.Println("fail to read HTTP body:", err)
		return
	}

	// преобразуем полученныq по сети слайс байт []byte в строку string
	httpRequestBodyString := string(httpRequestBody)

	// передаем строку, и она будет преобразована в какое-то число,
	// иначе будет выдана ошибка:
	paymentAmount, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		fmt.Println("fail to convert HTTP body to integer:", err)
		return
	}

	mtx.Lock()
	if money-paymentAmount >= 0 {
		money -= paymentAmount
		fmt.Println("Оплата прошла успешно:", money)
	}
	// проверки удалим, т.к. они нам больше не нужны - уже понятно,
	// что проверки на гонку данных работают корректно.
	// else {
	// 	fmt.Println("Не хватает денег на проведение оплаты!")
	// }
	mtx.Unlock()
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Println("fail to read HTTP request body:", err)
		return
	}

	httpRequestBodyString := string(httpRequestBody)

	saveAmount, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		fmt.Println("fail to convert HTTP body to integer:", err)
		return
	}

	/*
		в коде есть 2 критические секции с  if money.Load() в 2 хендлерах,
		из-за них происходит гонка данных, поэтому их нужно
		регулировать мьютексами - сделать последовательным выполнение:
		одна горутина блокирует переменную при откладывании денег в копилку,
		а другая после этого блокирует и списывает деньги при оплате.

		как только код доходит в двух хендлерах до блокировки мьютексом,
		то выполняется тот код, который дошел первым,
		а второй ждет свою эстафетную палочку
		(ждет разблокировку мьютекса первым занявшим).
	*/

	mtx.Lock()
	if money >= saveAmount {
		// взять из кошелька
		money -= saveAmount

		// положить в копилку
		bank += saveAmount

		fmt.Println("Новое значение переменной money:", money)
		fmt.Println("Новое значение переменной bank:", bank)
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

// 8:13:12 - далее тело HTTP-ответа и статус коды
