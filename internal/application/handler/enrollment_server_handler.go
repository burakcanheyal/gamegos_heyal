package handler

import (
	"gamegos_heyal/internal"
	"gamegos_heyal/internal/domain/dto"
	"gamegos_heyal/internal/domain/service"
	"gamegos_heyal/platform/validation"
	"gamegos_heyal/platform/zap"
	"github.com/gin-gonic/gin"
	"net/http"
)

type EnrollmentHandler struct {
	EnrollmentService service.EnrollmentService
}

func NewEnrollmentHandler(enrollmentService service.EnrollmentService) EnrollmentHandler {
	return EnrollmentHandler{EnrollmentService: enrollmentService}
}

func (h *EnrollmentHandler) Join(context *gin.Context) {
	enrollment := dto.EnrollmentDto{}

	if err := context.BindJSON(&enrollment); err != nil {
		zap.Logger.Error(err)
		context.JSON(http.StatusBadRequest, ErrorInJson())
		return
	}

	if err := validation.ValidateStruct(enrollment); err != nil {
		context.JSON(http.StatusBadRequest, ErrorInJson())
		return
	}

	enrollment, err := h.EnrollmentService.Join(enrollment)
	if err != nil {
		if err == internal.AlreadyEnrolled {
			context.JSON(http.StatusOK, enrollment)
			return
		}
		context.JSON(http.StatusInternalServerError, ErrorInternal())
		return
	}

	zap.Logger.Info("Oyuncu etkinliğe başarıyla kaydedildi")
	context.JSON(http.StatusOK, enrollment)
}
