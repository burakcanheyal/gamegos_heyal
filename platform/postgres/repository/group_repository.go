package repository

import (
	"errors"
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GroupRepository struct {
	db *gorm.DB
}

func NewGroupRepository(db *gorm.DB) GroupRepository {
	return GroupRepository{db}
}

func (g *GroupRepository) Create(group entity.Group) (entity.Group, error) {
	if err := g.db.Create(&group).Error; err != nil {
		return group, internal.DBNotCreated
	}
	return group, nil
}

func (g *GroupRepository) GetById(id int32) (entity.Group, error) {
	var group entity.Group
	if err := g.db.Preload("Event").Where("id = ?", id).First(&group).Error; err != nil {
		return group, internal.DBNotFound
	}
	return group, nil
}

func (g *GroupRepository) FindAvailableGroupForUpdate(eventId int32, category int8) (entity.Group, error) {
	var group entity.Group
	err := g.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("event_id = ? AND category = ? AND capacity < ?", eventId, category, 10).
			Order("created_at ASC").
			Limit(1).
			Find(&group).Error; err != nil {
			return err
		}
		return nil
	})
	return group, err
}

func (g *GroupRepository) IncrementCapacity(groupId int32) error {
	return g.db.Model(&entity.Group{}).
		Where("id = ?", groupId).
		Update("capacity", gorm.Expr("capacity + 1")).Error
}

func (g *GroupRepository) Update(group entity.Group) error {
	if err := g.db.Model(&entity.Group{}).
		Where("id = ?", group.Id).
		Updates(entity.Group{
			Capacity:  group.Capacity,
			UpdatedAt: group.UpdatedAt,
		}).Error; err != nil {
		return internal.DBNotUpdated
	}
	return nil
}

func (g *GroupRepository) GetAll() ([]entity.Group, int64, error) {
	var groups []entity.Group
	var total int64
	query := g.db.Model(&entity.Group{})
	if err := query.Preload("Event").Count(&total).Order("category ASC").Find(&groups).Error; err != nil {
		return groups, 0, err
	}
	return groups, total, nil
}
func (g *GroupRepository) GetByIdWithPlayers(groupId int32) ([]entity.Player, error) {
	var group entity.Group
	var players []entity.Player

	if err := g.db.Preload("Event").First(&group, "id = ?", groupId).Error; err != nil {
		if errors.Is(err, internal.DBNotFound) {
			return nil, internal.GroupNotFound
		}
		return nil, err
	}
	//Join ile gruba kayıtlı oyuncuların bilgilerini çekiyoruz

	err := g.db.Table("enrollments").
		Select("players.id, players.username, players.email, players.level").
		Joins("join players on players.id = enrollments.player_id").
		Where("enrollments.group_id = ?", groupId).
		Scan(&players).Error

	if err != nil {
		return nil, err
	}

	return players, nil
}
