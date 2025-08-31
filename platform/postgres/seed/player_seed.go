package seed

import (
	"gamegos_heyal/internal/domain/entity"
	"gorm.io/gorm"
	"time"
)

func PlayerSeed(db *gorm.DB) {

	now := time.Now()

	players := []entity.Player{
		// 1-20 level (13 oyuncu)
		{Id: 0, Username: "OyuncuBronz1", Email: "burakcanheyal@gmail.com", Level: 1, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz2", Email: "burakcanheyal@gmail.com", Level: 2, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz3", Email: "burakcanheyal@gmail.com", Level: 3, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz4", Email: "burakcanheyal@gmail.com", Level: 4, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz5", Email: "burakcanheyal@gmail.com", Level: 5, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz6", Email: "burakcanheyal@gmail.com", Level: 6, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz7", Email: "burakcanheyal@gmail.com", Level: 7, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz8", Email: "burakcanheyal@gmail.com", Level: 8, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz9", Email: "burakcanheyal@gmail.com", Level: 9, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz10", Email: "burakcanheyal@gmail.com", Level: 10, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz11", Email: "burakcanheyal@gmail.com", Level: 11, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz12", Email: "burakcanheyal@gmail.com", Level: 12, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuBronz13", Email: "burakcanheyal@gmail.com", Level: 13, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},

		// 21-49 level (13 oyuncu)
		{Id: 0, Username: "OyuncuSilver1", Email: "burakcanheyal@gmail.com", Level: 21, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver2", Email: "burakcanheyal@gmail.com", Level: 23, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver3", Email: "burakcanheyal@gmail.com", Level: 25, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver4", Email: "burakcanheyal@gmail.com", Level: 27, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver5", Email: "burakcanheyal@gmail.com", Level: 29, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver6", Email: "burakcanheyal@gmail.com", Level: 31, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver7", Email: "burakcanheyal@gmail.com", Level: 33, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver8", Email: "burakcanheyal@gmail.com", Level: 35, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver9", Email: "burakcanheyal@gmail.com", Level: 37, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver10", Email: "burakcanheyal@gmail.com", Level: 39, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver11", Email: "burakcanheyal@gmail.com", Level: 41, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver12", Email: "burakcanheyal@gmail.com", Level: 45, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuSilver13", Email: "burakcanheyal@gmail.com", Level: 49, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},

		// 50-99 level (13 oyuncu)
		{Id: 0, Username: "OyuncuGold1", Email: "burakcanheyal@gmail.com", Level: 50, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold2", Email: "burakcanheyal@gmail.com", Level: 55, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold3", Email: "burakcanheyal@gmail.com", Level: 60, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold4", Email: "burakcanheyal@gmail.com", Level: 65, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold5", Email: "burakcanheyal@gmail.com", Level: 70, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold6", Email: "burakcanheyal@gmail.com", Level: 75, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold7", Email: "burakcanheyal@gmail.com", Level: 80, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold8", Email: "burakcanheyal@gmail.com", Level: 85, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold9", Email: "burakcanheyal@gmail.com", Level: 87, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold10", Email: "burakcanheyal@gmail.com", Level: 90, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold11", Email: "burakcanheyal@gmail.com", Level: 93, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold12", Email: "burakcanheyal@gmail.com", Level: 96, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
		{Id: 0, Username: "OyuncuGold13", Email: "burakcanheyal@gmail.com", Level: 99, CreatedAt: now, UpdatedAt: nil, DeletedAt: nil},
	}

	var size int64
	db.Model(&players).Count(&size)
	if size == 0 {
		for _, u := range players {
			db.Create(&u)
		}
	}
}
