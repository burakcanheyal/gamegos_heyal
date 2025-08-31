package service

import (
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/dto"
	"gamegos_heyal/platform/app_log"
	"gamegos_heyal/platform/postgres/repository"
	"gamegos_heyal/platform/zap"
)

type PlayerService struct {
	playerRepo    repository.PlayerRepository
	appLogService app_log.ApplicationLogService
}

func NewPlayerService(playerRepo repository.PlayerRepository, appLogService app_log.ApplicationLogService) PlayerService {
	return PlayerService{playerRepo, appLogService}
}

func (s *PlayerService) GetById(id int32) (dto.PlayerDto, error) {
	var out dto.PlayerDto

	pl, err := s.playerRepo.GetById(id)
	if err != nil {
		s.appLogService.AddLog("Player", err)
		zap.Logger.Error(err)
		return out, err
	}
	if pl.Id == 0 {
		s.appLogService.AddLog("Player", internal.PlayerNotFound)
		zap.Logger.Error(internal.PlayerNotFound)
		return out, internal.PlayerNotFound
	}

	out = dto.PlayerDto{
		Id:       pl.Id,
		Username: pl.Username,
		Email:    pl.Email,
		Level:    pl.Level,
	}
	return out, nil
}
func (s *PlayerService) GetAll() ([]dto.PlayerDto, error) {
	var out []dto.PlayerDto

	pl, count, err := s.playerRepo.GetAllByPlayer()
	if err != nil {
		s.appLogService.AddLog("Player", err)
		zap.Logger.Error(err)
		return out, err
	}
	if count == 0 {
		s.appLogService.AddLog("Player", internal.PlayerNotFound)
		zap.Logger.Error(internal.PlayerNotFound)
		return out, internal.PlayerNotFound
	}

	for i, _ := range pl {
		out = append(out,
			dto.PlayerDto{
				Id:       pl[i].Id,
				Username: pl[i].Username,
				Email:    pl[i].Email,
				Level:    pl[i].Level,
			})
	}
	return out, nil
}
