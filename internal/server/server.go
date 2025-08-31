package server

import (
	"gamegos_heyal/internal/application/handler"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"time"
)

type WebServer struct {
	PlayerHandler     handler.PlayerHandler
	GroupHandler      handler.GroupHandler
	EventHandler      handler.EventHandler
	EnrollmentHandler handler.EnrollmentHandler
}

func NewWebServer(
	playerHandler handler.PlayerHandler,
	groupHandler handler.GroupHandler,
	eventHandler handler.EventHandler,
	enrollmentHandler handler.EnrollmentHandler,
) WebServer {
	return WebServer{
		PlayerHandler:     playerHandler,
		GroupHandler:      groupHandler,
		EventHandler:      eventHandler,
		EnrollmentHandler: enrollmentHandler,
	}
}

func (s *WebServer) SetupRoutes() {
	router := gin.Default()

	corsConfig := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}
	corsConfig.AllowAllOrigins = true
	router.Use(cors.New(corsConfig))

	// Player endpointleri
	player := router.Group("/player")
	player.GET("/:id", s.PlayerHandler.GetById)
	player.GET("/", s.PlayerHandler.GetAll)

	// Group endpointleri
	group := router.Group("/group")
	group.GET("/:id", s.GroupHandler.GetById)
	group.GET("/", s.GroupHandler.GetAll)

	// Event endpointleri
	event := router.Group("/event")
	event.GET("/:id", s.EventHandler.GetById)
	event.GET("/", s.EventHandler.GetAll)

	// Enrollment endpointleri
	enroll := router.Group("/enrollment")
	enroll.POST("/join", s.EnrollmentHandler.Join)

	router.Run("0.0.0.0:8001")
}
