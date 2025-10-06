package service

import (
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/dto"
	"gamegos_heyal/internal/domain/entity"
	"gamegos_heyal/internal/domain/enum"
	"gamegos_heyal/platform/app_log"
	"gamegos_heyal/platform/postgres/repository"
	"gamegos_heyal/platform/zap"
)

type EnrollmentService struct {
	playerRepo repository.PlayerRepository
	eventRepo  repository.EventRepository
	groupRepo  repository.GroupRepository
	enrollRepo repository.EnrollmentRepository
	appLog     app_log.ApplicationLogService
}

func NewEnrollmentService(
	playerRepo repository.PlayerRepository,
	eventRepo repository.EventRepository,
	groupRepo repository.GroupRepository,
	enrollRepo repository.EnrollmentRepository,
	appLog app_log.ApplicationLogService,
) EnrollmentService {
	return EnrollmentService{playerRepo, eventRepo, groupRepo, enrollRepo, appLog}
}

func (s *EnrollmentService) Join(enrollment dto.EnrollmentDto) (dto.EnrollmentDto, error) {
	var out dto.EnrollmentDto

	pl, err := s.playerRepo.GetById(enrollment.PlayerId)
	if err != nil || pl.Id == 0 {
		s.appLog.AddLog("Player", internal.PlayerNotFound)
		zap.Logger.Error(internal.PlayerNotFound)
		return out, internal.PlayerNotFound
	}

	ev, err := s.eventRepo.GetById(enrollment.EventId)
	if err != nil || ev.Id == 0 {
		s.appLog.AddLog("Event", internal.EventNotFound)
		zap.Logger.Error(internal.EventNotFound)
		return out, internal.EventNotFound
	}

	// atomic join
	enr, grp, err := s.enrollRepo.CreateEnrollmentAtomic(enrollment.EventId, enrollment.PlayerId, MapLevelToCategory(pl.Level))
	if err == internal.GroupCapacityFullOrNotCreated {
		grp = entity.Group{
			EventId:  ev.Id,
			Category: MapLevelToCategory(pl.Level),
			Capacity: 10,
		}
		grp, err = s.groupRepo.Create(grp)
		if grp.Id == 0 {
			return out, internal.GroupNotCreated
		}
		if err != nil {
			return out, err
		}
		enr, grp, err = s.enrollRepo.CreateEnrollmentAtomic(enrollment.EventId, enrollment.PlayerId, MapLevelToCategory(pl.Level))
		if err != nil {
			return out, err
		}
	} else if err != nil {
		if err == internal.AlreadyEnrolled {
			//duplicate value var mevcudu çek bas
			existing, err := s.enrollRepo.GetLastEnrollmentWithGroup(enrollment.EventId, enrollment.PlayerId)
			if err != nil {
				s.appLog.AddLog("Enrollment", err)
				zap.Logger.Error(err)
				return out, err
			}
			out = dto.EnrollmentDto{
				PlayerName:     pl.Username,
				EventName:      ev.Name,
				PlayerId:       pl.Id,
				EventId:        ev.Id,
				GroupId:        existing.GroupId,
				Message:        "Daha önce etkinliğe katılmış",
				EnrollmentDate: existing.CreatedAt,
			}
			return out, nil
		}
		s.appLog.AddLog("Enrollment", err)
		zap.Logger.Error(err)
		return out, err
	}

	out = dto.EnrollmentDto{
		PlayerName:     pl.Username,
		EventName:      ev.Name,
		PlayerId:       pl.Id,
		EventId:        ev.Id,
		GroupId:        grp.Id,
		Message:        "Etkinliğe yeni kayıt",
		EnrollmentDate: enr.CreatedAt,
	}
	return out, nil

}

func MapLevelToCategory(level int8) int8 {
	switch {
	case level >= 1 && level <= 20:
		return enum.CategoryBronze
	case level >= 21 && level <= 49:
		return enum.CategorySilver
	case level >= 50:
		return enum.CategoryGold
	default:
		return enum.UndefinedCategory
	}
}
