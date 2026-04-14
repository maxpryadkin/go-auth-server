package hello

import (
	"fmt"
	"net/http"
)

// Структура хандлера
type HelloHandler struct{}

// Инстанс нашего HelloHandler{}
func NewHelloHandler(router *http.ServeMux) {
	handler := &HelloHandler{}
	router.HandleFunc("/hello", handler.Hello())
}

// Метод нашего обработчика
func (handler *HelloHandler) Hello() http.HandlerFunc {
	return func(w http.ResponseWriter, reg *http.Request) {
		fmt.Println("Hello")
	}
}
