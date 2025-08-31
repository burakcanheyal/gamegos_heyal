package entity

import "time"

// Maksimum level 99 ye kadar olarak düşünüldü
// Oyuncunun emaili etkinliğe katıldığında bilgilendirme maili atabilmek için saklandı
// Kullanıcının seviyesi saklanıp program içinde dynamic bir şekilde grup ataması yapılacaktır
// Olası bir grup değişiminde mevcutta kayıtlı kullanıcıların negatif etkilenmemesi için böyle bir yol tercih edildi.
type Player struct {
	Id        int32      `gorm:"AUTO_INCREMENT;primaryKey;column:id"`
	Username  string     `gorm:"type:varchar(32);unique;not null;column:username"`
	Email     string     `gorm:"column:email;not null"`
	Level     int8       `gorm:"type:smallint;column:level;not null"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
}
