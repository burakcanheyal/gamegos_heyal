package service

import (
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/dto"
	"gamegos_heyal/internal/domain/enum"
	"gamegos_heyal/platform/app_log"
	"gamegos_heyal/platform/postgres/repository"
	"gamegos_heyal/platform/zap"
)

type GroupService struct {
	groupRepo     repository.GroupRepository
	appLogService app_log.ApplicationLogService
}

func NewGroupService(groupRepo repository.GroupRepository, appLogService app_log.ApplicationLogService) GroupService {
	return GroupService{groupRepo, appLogService}
}

func (s *GroupService) GetById(id int32) (dto.GroupDto, error) {
	var out dto.GroupDto

	g, err := s.groupRepo.GetById(id)
	if err != nil {
		s.appLogService.AddLog("Group", err)
		zap.Logger.Error(err)
		return out, err
	}
	if g.Id == 0 {
		s.appLogService.AddLog("Group", internal.GroupNotFound)
		zap.Logger.Error(internal.GroupNotFound)
		return out, internal.GroupNotFound
	}

	players, err := s.groupRepo.GetByIdWithPlayers(id)
	if err != nil {
		s.appLogService.AddLog("Group", err)
		zap.Logger.Error(err)
		return out, err
	}
	var playerDtos []dto.PlayerDto
	for _, p := range players {
		playerDtos = append(playerDtos, dto.PlayerDto{
			Id:       p.Id,
			Username: p.Username,
			Email:    p.Email,
			Level:    p.Level,
		})
	}

	out = dto.GroupDto{
		Id:           g.Id,
		EventId:      g.EventId,
		EventName:    g.Event.Name,
		Category:     mapCategoryName(g.Category),
		CapacityLeft: int8(10 - g.Capacity),
		Players:      playerDtos,
	}
	return out, nil
}
func (s *GroupService) GetAll() ([]dto.GroupDto, error) {
	var out []dto.GroupDto

	gr, count, err := s.groupRepo.GetAll()
	if err != nil {
		s.appLogService.AddLog("Group", err)
		zap.Logger.Error(err)
		return out, err
	}
	if count == 0 {
		s.appLogService.AddLog("Group", internal.GroupNotFound)
		zap.Logger.Error(internal.GroupNotFound)
		return out, internal.GroupNotFound
	}

	for i, _ := range gr {
		players, err := s.groupRepo.GetByIdWithPlayers(gr[i].Id)
		if err != nil {
			s.appLogService.AddLog("Group", err)
			zap.Logger.Error(err)
			return out, err
		}
		var playerDtos []dto.PlayerDto
		for _, p := range players {
			playerDtos = append(playerDtos, dto.PlayerDto{
				Id:       p.Id,
				Username: p.Username,
				Email:    p.Email,
				Level:    p.Level,
			})
		}
		out = append(out,
			dto.GroupDto{
				Id:           gr[i].Id,
				EventId:      gr[i].EventId,
				EventName:    gr[i].Event.Name,
				Category:     mapCategoryName(gr[i].Category),
				CapacityLeft: int8(10 - gr[i].Capacity),
				Players:      playerDtos,
			})
	}
	return out, nil
}

func mapCategoryName(cat int8) string {
	switch cat {
	case enum.CategoryBronze:
		return "Bronze"
	case enum.CategorySilver:
		return "Silver"
	case enum.CategoryGold:
		return "Gold"
	default:
		return "Belirtilmemiş Grup"
	}
}
