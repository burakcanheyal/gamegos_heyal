package service_test

import (
	"gamegos_heyal/platform/postgres/repository"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"gamegos_heyal/internal/domain/dto"
	"gamegos_heyal/internal/domain/entity"
	"gamegos_heyal/internal/domain/enum"
	"gamegos_heyal/internal/domain/service"
	"gamegos_heyal/platform/app_log"
)

// ---------------- Helper: setup service with in-memory DB ----------------
func setupTestService(t *testing.T) (service.EnrollmentService, *gorm.DB) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	// Schema migrate
	db.AutoMigrate(&entity.Player{}, &entity.Event{}, &entity.Group{}, &entity.Enrollment{})

	playerRepo := repository.NewPlayerRepository(db)
	eventRepo := repository.NewEventRepository(db)
	groupRepo := repository.NewGroupRepository(db)
	enrollRepo := repository.NewEnrollmentRepository(db)
	appLog := app_log.NewApplicationLogService(app_log.NewApplicationLogRepository(db))

	svc := service.NewEnrollmentService(playerRepo, eventRepo, groupRepo, enrollRepo, appLog)
	return svc, db
}

// ---------------- Tests ----------------
//New Enrollment Test
//Already Enroll Test
//Group Capacity Full Test
//Map Level to Category Test

func TestJoin_NewEnrollment_Success(t *testing.T) {
	svc, db := setupTestService(t)

	// Seed player and event
	player := entity.Player{Id: 1, Username: "Player1", Level: 10}
	event := entity.Event{Id: 1, Name: "Event1"}
	db.Create(&player)
	db.Create(&event)

	out, err := svc.Join(dto.EnrollmentDto{PlayerId: 1, EventId: 1})
	assert.NoError(t, err)
	assert.Equal(t, int32(1), out.PlayerId)
	assert.Equal(t, "Etkinliğe yeni kayıt", out.Message)
}

func TestJoin_AlreadyEnrolled(t *testing.T) {
	svc, db := setupTestService(t)

	player := entity.Player{Id: 1, Username: "Player1", Level: 10}
	event := entity.Event{Id: 1, Name: "Event1"}
	db.Create(&player)
	db.Create(&event)

	// Önce enrollment oluştur
	group := entity.Group{Id: 1, EventId: 1, Category: enum.CategoryBronze, Capacity: 1}
	db.Create(&group)
	enrollment := entity.Enrollment{PlayerId: 1, EventId: 1, GroupId: 1, CreatedAt: time.Now()}
	db.Create(&enrollment)

	out, err := svc.Join(dto.EnrollmentDto{PlayerId: 1, EventId: 1})
	assert.NoError(t, err)
	assert.Equal(t, int32(1), out.GroupId)
	assert.Equal(t, "Daha önce etkinliğe katılmış", out.Message)
}

func TestJoin_GroupCapacityFull_NewGroupCreated(t *testing.T) {
	svc, db := setupTestService(t)

	player := entity.Player{Id: 1, Username: "Player1", Level: 10}
	event := entity.Event{Id: 1, Name: "Event1"}
	db.Create(&player)
	db.Create(&event)

	// Var olan grup kapasite dolu
	groupFull := entity.Group{Id: 1, EventId: 1, Category: enum.CategoryBronze, Capacity: 10}
	db.Create(&groupFull)

	// Join çağırınca sistem yeni grup oluşturacak
	out, err := svc.Join(dto.EnrollmentDto{PlayerId: 1, EventId: 1})
	assert.NoError(t, err)
	assert.NotEqual(t, int32(1), out.GroupId)
	assert.Equal(t, "Etkinliğe yeni kayıt", out.Message)
}
func TestMapLevelToCategory(t *testing.T) {
	tests := []struct {
		level    int8
		expected int8
	}{
		{0, enum.UndefinedCategory},
		{5, enum.CategoryBronze},
		{20, enum.CategoryBronze},
		{21, enum.CategorySilver},
		{49, enum.CategorySilver},
		{50, enum.CategoryGold},
		{100, enum.CategoryGold},
	}

	for _, tt := range tests {
		got := service.MapLevelToCategory(tt.level)
		assert.Equal(t, tt.expected, got, "Level: %d", tt.level)
	}
}
