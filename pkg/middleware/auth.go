package middleware

import (
	"fmt"
	"net/http"
	"strings"
)

func IsAuthed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Вытаскиваем данные из Authorization
		authedHeader := r.Header.Get("Authorization")
		// Берем токен
		token := strings.TrimPrefix(authedHeader, "Bearer ")

		fmt.Println(token)
		next.ServeHTTP(w, r)
	})
}
