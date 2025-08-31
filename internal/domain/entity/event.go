package entity

import "time"

//Eventlerin aktifliğini takip etme amacıyla status column'u eklendi.

type Event struct {
	Id        int32      `gorm:"AUTO_INCREMENT;primaryKey;column:id"`
	Name      string     `gorm:"type:varchar(32);unique;not null;column:name"`
	Status    int8       `gorm:"type:smallint;column:status;not null"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
}
