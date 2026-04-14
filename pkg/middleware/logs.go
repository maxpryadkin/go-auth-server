package middleware

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		// Настраиваем WrapperWriter
		wrapper := &WrapperWriter{
			ResponseWriter: w,
			StatusCode:     http.StatusOK,
		}
		//
		fmt.Println("Hello Logging")
		// Подключаем
		next.ServeHTTP(wrapper, r)
		// Выоводим в консоль свединия когда и куда пошел пользователь
		log.Println(wrapper.StatusCode, r.Method, r.URL.Path, time.Since(start))
	})
}
