package entity

import "time"

//Oyuncunun hangi event'e hangi grup ile katıldığının takibi için ilgili giriş objesi oluşturuldu.

type Enrollment struct {
	Id        int32     `gorm:"AUTO_INCREMENT;primaryKey;column:id"`
	PlayerId  int32     `gorm:"foreign_key;not null"`
	EventId   int32     `gorm:"foreign_key;not null"`
	GroupId   int32     `gorm:"foreign_key;not null"`
	Player    Player    `gorm:"foreign_key:PlayerId"`
	Event     Event     `gorm:"foreign_key:EventId"`
	Group     Group     `gorm:"foreign_key:GroupId"`
	CreatedAt time.Time `gorm:"column:created_at"`
}
