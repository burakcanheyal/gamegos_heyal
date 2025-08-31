package repository

import (
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/entity"
	"gorm.io/gorm"
)

type PlayerRepository struct {
	db *gorm.DB
}

func NewPlayerRepository(db *gorm.DB) PlayerRepository {
	p := PlayerRepository{db}
	return p
}

func (p *PlayerRepository) GetById(id int32) (entity.Player, error) {
	var player entity.Player
	if err := p.db.Model(&player).Where("id=?", id).Scan(&player).Error; err != nil {
		return player, internal.DBNotFound
	}
	return player, nil
}

func (p *PlayerRepository) Update(player entity.Player) error {
	if err := p.db.Model(&player).Where("id=?", player.Id).Updates(
		entity.Player{
			Level:     player.Level,
			UpdatedAt: player.UpdatedAt,
		}).Error; err != nil {
		return internal.DBNotUpdated
	}
	return nil
}
func (p *PlayerRepository) GetAllByPlayer() ([]entity.Player, int64, error) {
	var playerList []entity.Player
	var total int64
	listQuery := p.db.Find(&playerList)

	if err := listQuery.Count(&total).Find(&playerList).Error; err != nil {
		return playerList, 0, err
	}
	return playerList, total, nil
}
