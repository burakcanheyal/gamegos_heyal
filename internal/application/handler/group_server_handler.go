package handler

import (
	"fmt"
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/service"
	"gamegos_heyal/platform/zap"
	"github.com/gin-gonic/gin"
	"net/http"
)

type GroupHandler struct {
	GroupService service.GroupService
}

func NewGroupHandler(groupService service.GroupService) GroupHandler {
	return GroupHandler{GroupService: groupService}
}

// GetById grup bilgilerini getirir
func (g *GroupHandler) GetById(context *gin.Context) {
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

	group, err := g.GroupService.GetById(id)
	if err != nil {
		if err == internal.GroupNotFound {
			context.JSON(http.StatusNotFound, StatusNotFound())
			return
		}
		context.JSON(http.StatusInternalServerError, ErrorInternal())
		return
	}

	zap.Logger.Info("Grup bilgileri görüntüleme başarılı")
	context.JSON(http.StatusOK, group)
}
func (g *GroupHandler) GetAll(context *gin.Context) {
	group, err := g.GroupService.GetAll()
	if err != nil {
		if err == internal.GroupNotFound {
			context.JSON(http.StatusNotFound, StatusNotFound())
			return
		}
		context.JSON(http.StatusInternalServerError, ErrorInternal())
		return
	}

	zap.Logger.Info("Grup bilgileri görüntüleme başarılı")
	context.JSON(http.StatusOK, group)
}
