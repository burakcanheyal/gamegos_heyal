package service

import (
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/dto"
	"gamegos_heyal/platform/app_log"
	"gamegos_heyal/platform/postgres/repository"
	"gamegos_heyal/platform/zap"
)

type EventService struct {
	eventRepo     repository.EventRepository
	appLogService app_log.ApplicationLogService
}

func NewEventService(eventRepo repository.EventRepository, appLogService app_log.ApplicationLogService) EventService {
	return EventService{eventRepo, appLogService}
}

func (s *EventService) GetById(id int32) (dto.EventDto, error) {
	var out dto.EventDto

	ev, err := s.eventRepo.GetById(id)
	if err != nil {
		s.appLogService.AddLog("Event", err)
		zap.Logger.Error(err)
		return out, err
	}
	if ev.Id == 0 {
		s.appLogService.AddLog("Event", internal.EventNotFound)
		zap.Logger.Error(internal.EventNotFound)
		return out, internal.EventNotFound
	}

	out = dto.EventDto{
		Id:     ev.Id,
		Name:   ev.Name,
		Status: ev.Status,
	}
	return out, nil
}
func (s *EventService) GetAll() ([]dto.EventDto, error) {
	var out []dto.EventDto

	ev, count, err := s.eventRepo.GetAllByEvent()
	if err != nil {
		s.appLogService.AddLog("Event", err)
		zap.Logger.Error(err)
		return out, err
	}
	if count == 0 {
		s.appLogService.AddLog("Event", internal.EventNotFound)
		zap.Logger.Error(internal.EventNotFound)
		return out, internal.EventNotFound
	}

	for i, _ := range ev {
		out = append(out,
			dto.EventDto{
				Id:     ev[i].Id,
				Name:   ev[i].Name,
				Status: ev[i].Status,
			})
	}
	return out, nil
}
