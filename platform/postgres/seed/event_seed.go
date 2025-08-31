package seed

import (
	"gamegos_heyal/internal/domain/entity"
	"gorm.io/gorm"
	"time"
)

func EventSeed(db *gorm.DB) {
	now := time.Now()

	events := []entity.Event{
		{
			Id:        0,
			Name:      "Etkinlik1",
			Status:    1,
			CreatedAt: now,
			UpdatedAt: nil,
			DeletedAt: nil,
		},
	}

	var size int64
	db.Model(&events).Count(&size)
	if size == 0 {
		for _, u := range events {
			db.Create(&u)
		}
	}
}
