package auth

import (
	"my-server/configs"
	"my-server/pkg/jwt"
	"my-server/pkg/request"
	"my-server/pkg/response"
	"net/http"
)

// Зависимости хендлера
type AuthHandlerDeps struct {
	*configs.Config
	*AuthService
}

// Структура хандлера
type AuthHandler struct {
	*configs.Config
	*AuthService
}

// Инстанс нашего HelloHandler{}
func NewAuthHandler(router *http.ServeMux, deps AuthHandlerDeps) {
	// добавляем зависимость от config
	handler := &AuthHandler{
		Config:      deps.Config,
		AuthService: deps.AuthService,
	}
	router.HandleFunc("POST /auth/login", handler.Login())
	router.HandleFunc("POST /auth/register", handler.Register())
}

// Метод нашего обработчика /login
func (handler *AuthHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Обращаемся к HandleBody
		body, err := request.HandleBody[LoginRequest](&w, r)
		if err != nil {
			return
		}
		// Принимаем из body Email и Password
		email, err := handler.AuthService.Login(body.Email, body.Password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		// Генерируем токент jwt
		token, err := jwt.NewJWT(handler.Config.Auth.Secret).Create(jwt.JWTData{
			Email: email,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		//
		data := LoginResponse{
			Token: token,
		}
		response.Json(w, data, 200)
	}
}

// Метод нашего обработчика /register
func (handler *AuthHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Обращаемся к HandleBody
		body, err := request.HandleBody[RegisterRequest](&w, r)
		if err != nil {
			return
		}
		// Принимаем из body
		email, err := handler.AuthService.Register(body.Email, body.Password, body.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		// Генерируем токент jwt
		token, err := jwt.NewJWT(handler.Config.Auth.Secret).Create(jwt.JWTData{
			Email: email,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := RegisterResponse{
			Token: token,
		}
		response.Json(w, data, 200)
	}
}
