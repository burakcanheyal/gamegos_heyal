package handler

import (
	"fmt"
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/service"
	"gamegos_heyal/platform/zap"
	"github.com/gin-gonic/gin"
	"net/http"
)

type EventHandler struct {
	EventService service.EventService
}

func NewEventHandler(eventService service.EventService) EventHandler {
	return EventHandler{EventService: eventService}
}

func (e *EventHandler) GetById(context *gin.Context) {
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

	event, err := e.EventService.GetById(id)
	if err != nil {
		if err == internal.EventNotFound {
			context.JSON(http.StatusNotFound, StatusNotFound())
			return
		}
		context.JSON(http.StatusInternalServerError, ErrorInternal())
		return
	}

	zap.Logger.Info("Etkinlik bilgileri görüntüleme başarılı")
	context.JSON(http.StatusOK, event)
}
func (e *EventHandler) GetAll(context *gin.Context) {
	event, err := e.EventService.GetAll()
	if err != nil {
		if err == internal.EventNotFound {
			context.JSON(http.StatusNotFound, StatusNotFound())
			return
		}
		context.JSON(http.StatusInternalServerError, ErrorInternal())
		return
	}

	zap.Logger.Info("Etkinliklerin bilgilerini görüntüleme başarılı")
	context.JSON(http.StatusOK, event)
}
