package stat

import (
	"my-server/pkg/db"
	"time"

	"gorm.io/datatypes"
)

type StatRepository struct {
	*db.Db
}

func NewStatRepository(db *db.Db) *StatRepository {
	return &StatRepository{
		Db: db,
	}
}

// Методы
func (repo *StatRepository) AddClick(linkId uint) {
	var stat Stat
	currentDate := datatypes.Date(time.Now())

	// Создаем запрос для поиска в базе данных
	repo.Db.Find(&stat, "link_id = ? and data = ?", linkId, currentDate)

	// Если ничего нет то создаем
	if stat.ID == 0 {
		repo.Db.Create(&Stat{
			LinkId: linkId,
			Clicks: 1,
			Date:   currentDate,
		})
	} else {
		// Если есть то обновляем
		stat.Clicks += 1
		repo.Db.Save(&stat)
	}
}
