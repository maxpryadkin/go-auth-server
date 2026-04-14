package user

import "gorm.io/gorm"

type User struct {
	gorm.Model
	// Email используем как уникальный идентификатор для поиска,
	// добавляем его в индекс с помощью структурного тега.
	Email    string `gorm:"index"`
	Password string
	Name     string
}
