package cmd

import (
	"gamegos_heyal/internal/application/handler"
	"gamegos_heyal/internal/domain/dto"
	"gamegos_heyal/internal/domain/service"
	"gamegos_heyal/internal/server"
	"gamegos_heyal/platform/app_log"
	"gamegos_heyal/platform/postgres"
	"gamegos_heyal/platform/postgres/repository"
	"gamegos_heyal/platform/zap"
	"github.com/spf13/viper"
	"log"
)

func init() {
	zap.Logger.Info("Env dosyaları okunuyor")

	viper.AddConfigPath(".")
	viper.SetConfigType("env")
	viper.SetConfigName("dev.env")
	err := viper.ReadInConfig()
	if err != nil {
		log.Println(err)
	}
}

func Setup() {
	zap.Logger.Info("Setup Başlatıldı")
	config := dto.Config{}
	err := viper.Unmarshal(&config)
	if err != nil {
		log.Println(err)
	}
	log.Println(config)
	db, err := postgres.InitializeDatabase(config.DBURL)
	if err != nil {
		log.Println(err)
	}

	err = app_log.InitializeAppLogDatabase(db)
	if err != nil {
		log.Println(err)
	}

	playerRepository := repository.NewPlayerRepository(db)
	groupRepository := repository.NewGroupRepository(db)
	eventRepository := repository.NewEventRepository(db)
	enrollmentRepository := repository.NewEnrollmentRepository(db)
	applicationLogRepository := app_log.NewApplicationLogRepository(db)

	appLogService := app_log.NewApplicationLogService(applicationLogRepository)

	playerService := service.NewPlayerService(playerRepository, appLogService)
	groupService := service.NewGroupService(groupRepository, appLogService)
	eventService := service.NewEventService(eventRepository, appLogService)
	enrollmentService := service.NewEnrollmentService(playerRepository, eventRepository, groupRepository, enrollmentRepository, appLogService)

	playerHandler := handler.NewPlayerHandler(playerService)
	groupHandler := handler.NewGroupHandler(groupService)
	eventHandler := handler.NewEventHandler(eventService)
	enrollmentHandler := handler.NewEnrollmentHandler(enrollmentService)

	webServer := server.NewWebServer(
		playerHandler,
		groupHandler,
		eventHandler,
		enrollmentHandler,
	)

	webServer.SetupRoutes()
}
