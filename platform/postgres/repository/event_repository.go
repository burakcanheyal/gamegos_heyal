package repository

import (
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/entity"
	"gamegos_heyal/internal/domain/enum"
	"gorm.io/gorm"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) EventRepository {
	e := EventRepository{db}
	return e
}

func (e *EventRepository) GetById(id int32) (entity.Event, error) {
	var event entity.Event
	if err := e.db.Model(&event).Where("status != ?", enum.EventDeletedStatus).Where("id=?", id).Scan(&event).Error; err != nil {
		return event, internal.DBNotFound
	}
	return event, nil
}
func (e *EventRepository) GetByName(name string) (entity.Event, error) {
	var event entity.Event
	if err := e.db.Model(&event).Where("status != ?", enum.EventDeletedStatus).Where("name=?", name).Scan(&event).Error; err != nil {
		return event, err
	}
	return event, nil
}

func (e *EventRepository) Update(event entity.Event) error {
	if err := e.db.Model(&event).Where("status != ?", enum.EventDeletedStatus).Where("id=?", event.Id).Updates(
		entity.Group{
			UpdatedAt: event.UpdatedAt,
		}).Error; err != nil {
		return internal.DBNotUpdated
	}
	return nil
}
func (e *EventRepository) GetAllByEvent() ([]entity.Event, int64, error) {
	var eventList []entity.Event
	var total int64
	listQuery := e.db.Find(&eventList)

	if err := listQuery.Count(&total).Find(&eventList).Error; err != nil {
		return eventList, 0, err
	}
	return eventList, total, nil
}
