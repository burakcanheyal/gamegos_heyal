package entity

import "time"

//Grouplar gideceği evente bağlandı
//Grupların içerdiği categoryler(bronz,silver,gold) yine enum tablelarla takip için int8 formatıyla saklandı

type Group struct {
	Id        int32      `gorm:"AUTO_INCREMENT;primaryKey;column:id"`
	EventId   int32      `gorm:"foreign_key;not null"`
	Category  int8       `gorm:"type:smallint;column:category;not null"`
	Capacity  int8       `gorm:"type:smallint;column:capacity;not null"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
	Event     Event      `gorm:"foreign_key:EventId"`
}
