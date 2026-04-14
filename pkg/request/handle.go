package request

import (
	"my-server/pkg/response"
	"net/http"
)

func HandleBody[T any](w *http.ResponseWriter, r *http.Request) (*T, error) {
	// Выносим обрабчик получения body
	body, err := Decoder[T](r.Body)
	if err != nil {
		response.Json(*w, err.Error(), 402)
		return nil, err
	}

	// Обрабочик проверки валидации
	err = isValid(body)
	if err != nil {
		response.Json(*w, err.Error(), 402)
		return nil, err
	}

	// если все декодировано и провалидировано то return
	return &body, nil
}
