package handler

import (
	"fmt"
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/service"
	"gamegos_heyal/platform/zap"
	"github.com/gin-gonic/gin"
	"net/http"
)

type PlayerHandler struct {
	PlayerService service.PlayerService
}

func NewPlayerHandler(playerService service.PlayerService) PlayerHandler {
	return PlayerHandler{PlayerService: playerService}
}

func (p *PlayerHandler) GetById(context *gin.Context) {
	idParam := context.Param("id")
	if idParam == "" {
		zap.Logger.Error("ID parametresi eksik")
		context.JSON(http.StatusBadRequest, MissingId())
		return
	}

	var id int32
	_, err := fmt.Sscan(idParam, &id)
	if err != nil {
		zap.Logger.Error(err)
		context.JSON(http.StatusBadRequest, FalseIdFormat())
		return
	}

	player, err := p.PlayerService.GetById(id)
	if err != nil {
		if err == internal.PlayerNotFound {
			context.JSON(http.StatusNotFound, StatusNotFound())
			return
		}
		context.JSON(http.StatusInternalServerError, ErrorInternal())
		return
	}

	zap.Logger.Info("Oyuncu bilgileri görüntüleme başarılı")
	context.JSON(http.StatusOK, player)
}

func (p *PlayerHandler) GetAll(context *gin.Context) {

	player, err := p.PlayerService.GetAll()
	if err != nil {
		if err == internal.PlayerNotFound {
			context.JSON(http.StatusNotFound, StatusNotFound())
			return
		}
		context.JSON(http.StatusInternalServerError, ErrorInternal())
		return
	}

	zap.Logger.Info("Tüm oyuncuların bilgilerini görüntüleme başarılı")
	context.JSON(http.StatusOK, player)
}
