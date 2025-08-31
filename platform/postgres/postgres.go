package postgres

import (
	"gamegos_heyal/internal/domain/entity"
	"gamegos_heyal/platform/postgres/seed"
	"gamegos_heyal/platform/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitializeDatabase(dsn string) (*gorm.DB, error) {
	db := ConnectToDb(dsn)
	err := db.AutoMigrate(
		&entity.Player{},
		&entity.Event{},
		&entity.Group{},
		&entity.Enrollment{},
	)
	if err != nil {
		return nil, err
	}

	seed.PlayerSeed(db)
	seed.EventSeed(db)

	return db, nil
}
func ConnectToDb(dsn string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		zap.Logger.Fatalf("Failed to connect the database %s", err)
	}
	return db
}
