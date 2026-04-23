package main

import (
	"my-server/internal/link"
	"my-server/internal/stat"
	"my-server/internal/user"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Читаем env файл
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}
	// Создаем подключение к базе данных
	db, err := gorm.Open(postgres.Open(os.Getenv("DSN")), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	// Вызываем автомиграцию
	db.AutoMigrate(&link.Link{}, &user.User{}, &stat.Stat{})
}
