package repository

import (
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

type EnrollmentRepository struct {
	db *gorm.DB
}

func NewEnrollmentRepository(db *gorm.DB) EnrollmentRepository {
	return EnrollmentRepository{db}
}

func (e *EnrollmentRepository) Create(enrollment entity.Enrollment) (entity.Enrollment, error) {
	if err := e.db.Create(&enrollment).Error; err != nil {
		return enrollment, internal.DBNotCreated
	}
	return enrollment, nil
}

func (e *EnrollmentRepository) ExistsByEventAndPlayer(eventId, playerId int32) (bool, error) {
	var count int64
	err := e.db.Model(&entity.Enrollment{}).
		Where("event_id = ? AND player_id = ?", eventId, playerId).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (e *EnrollmentRepository) GetLastEnrollmentWithGroup(eventId, playerId int32) (entity.Enrollment, error) {
	var enr entity.Enrollment
	// Group objesini de doldur
	err := e.db.Preload("Group").
		Where("event_id = ? AND player_id = ?", eventId, playerId).
		Order("created_at DESC").
		First(&enr).Error
	if err != nil {
		return enr, err
	}
	return enr, nil
}

func (e *EnrollmentRepository) CreateEnrollmentAtomic(eventId, playerId int32, category int8) (entity.Enrollment, entity.Group, error) {
	var enr entity.Enrollment
	var grp entity.Group

	err := e.db.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&entity.Enrollment{}).
			Where("event_id = ? AND player_id = ?", eventId, playerId).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return internal.AlreadyEnrolled
		}

		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("event_id = ? AND category = ? AND capacity <= ? AND capacity > ?", eventId, category, 10, 0).
			Order("created_at ASC").
			Limit(1).
			First(&grp).Error

		if err == gorm.ErrRecordNotFound {
			// Grup yok veya dolu
			return internal.GroupCapacityFullOrNotCreated
		}
		if err != nil {
			return err
		}

		if grp.Capacity >= 10 && grp.Capacity < 0 {
			return internal.GroupCapacityFullOrNotCreated
		}

		enr = entity.Enrollment{
			PlayerId:  playerId,
			EventId:   eventId,
			GroupId:   grp.Id,
			CreatedAt: time.Now(),
		}
		if err := tx.Create(&enr).Error; err != nil {
			return err
		}

		grp.Capacity--
		if err := tx.Save(&grp).Error; err != nil {
			return err
		}

		return nil
	})

	return enr, grp, err
}

func (e *EnrollmentRepository) GetById(id int32) (entity.Enrollment, error) {
	var enrollment entity.Enrollment
	if err := e.db.Where("id=?", id).First(&enrollment).Error; err != nil {
		return enrollment, internal.DBNotFound
	}
	return enrollment, nil
}

func (e *EnrollmentRepository) GetByUserId(userId int32) ([]entity.Enrollment, error) {
	var enrollments []entity.Enrollment
	if err := e.db.Where("player_id=?", userId).Find(&enrollments).Error; err != nil {
		return nil, err
	}
	return enrollments, nil
}

func (e *EnrollmentRepository) GetAll() ([]entity.Enrollment, int64, error) {
	var list []entity.Enrollment
	var total int64
	q := e.db.Model(&entity.Enrollment{})
	if err := q.Count(&total).Find(&list).Error; err != nil {
		return list, 0, err
	}
	return list, total, nil
}
