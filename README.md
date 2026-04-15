# Сервер GO
Реализация регистрации и входа пользователя.

## Установленные библиотеки
gorm.io/gorm - 
gorm.io/driver/postgres - 
github.com/joho/godotenv - 
github.com/go-playground/validator/v10 - 
golang.org/x/crypto/bcrypt - 
github.com/golang-jwt/jwt/v5 - 

## docker-compose.yml

name: server_go
services:
  postgres:
    container_name: postgres_go
    image: postgres:16.4
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: my_password
      PGDATA: /data/postgres
    volumes:
      - ./postgres-data:/data/postgres
    ports:
      - "5432:5432"
