package main

import (
	"fmt"
	"my-server/configs"
	"my-server/internal/auth"
	"my-server/internal/link"
	"my-server/internal/stat"
	"my-server/internal/user"
	"my-server/pkg/db"
	"my-server/pkg/event"
	"my-server/pkg/middleware"
	"net/http"
)

func main() {
	conf := configs.LoadConfig()
	router := http.NewServeMux()
	db := db.NewDb(conf)
	// EventBus для обработки событий
	eventBus := event.NewEventBus()

	// Repositories
	linkRepository := link.NewLinkRepository(db)
	userRepository := user.NewUserRepository(db)
	statRepository := stat.NewStatRepository(db)

	// Services
	authServise := auth.NewAuthService(userRepository)
	statService := stat.NewStatService(&stat.StatServiceDeps{
		EventBus:       eventBus,
		StatRepository: statRepository,
	})

	// Handler
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		AuthService: authServise,
		Config:      conf,
	})
	link.NewLinkHandler(router, link.LinkHandlerDeps{
		LinkRepository: linkRepository,
		EventBus:       eventBus,
		Config:         conf,
	})

	// Middlewares
	stack := middleware.Chain(
		middleware.CORS,
		middleware.Logging,
	)

	// Server
	server := http.Server{
		Addr:    ":8081",
		Handler: stack(router),
	}

	// Инициализируем statService и запускаем в горутине,
	// чтобы не блокировать наше приложение
	go statService.AddClick()

	fmt.Println("Server is listening on port 8081")
	server.ListenAndServe()
}
