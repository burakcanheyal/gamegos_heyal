package internal

import "errors"

var (
	DBNotCreated = errors.New("Kayıt oluşturulamadı")
	DBNotFound   = errors.New("Kayıt bulunamadı")
	DBNotUpdated = errors.New("Kayıt güncellenemedi")
	DBNotDeleted = errors.New("Kayıt silinemedi")

	AlreadyEnrolled = errors.New("Oyuncu zaten seçili etkinliğe kayıtlı")

	PlayerNotFound = errors.New("Oyuncu bulunamadı")

	EventNotFound = errors.New("Seçili etkinlik bulunamadı")

	GroupNotFound                 = errors.New("Seçili grup bulunamadı")
	GroupNotCreated               = errors.New("Grup oluşturulamadı")
	GroupCapacityFullOrNotCreated = errors.New("Grup dolu yada oluşturulmamış")
)
