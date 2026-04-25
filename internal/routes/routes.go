package routes

import (
	"smart-class-schedule-analyzer/internal/handlers"
	"smart-class-schedule-analyzer/internal/repositories"
	"smart-class-schedule-analyzer/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	router := gin.Default()

	// Dependency Injection Schedule
	scheduleRepo := repositories.NewScheduleRepository(db)
	scheduleService := services.NewScheduleService(scheduleRepo)
	scheduleHandler := handlers.NewScheduleHandler(scheduleService)

	// Dependency Injection Profile
	profileRepo := repositories.NewProfileRepository(db)
	profileService := services.NewProfileService(profileRepo)
	profileHandler := handlers.NewProfileHandler(profileService)

	// Dependency Injection Import KSM
	importService := services.NewImportService(scheduleService)
	importHandler := handlers.NewImportHandler(importService)

	// Serve Static Files
	router.Static("/web", "./web")
	router.Static("/uploads", "./uploads")

	router.GET("/", func(c *gin.Context) {
		c.File("./web/index.html")
	})

	api := router.Group("/api")
	{
		// Endpoint Schedules
		schedules := api.Group("/schedules")
		{
			schedules.GET("/search", scheduleHandler.SearchSchedules)
			schedules.GET("/conflicts", scheduleHandler.GetConflicts)
			schedules.GET("/sorted", scheduleHandler.GetSortedSchedules)
			schedules.GET("/analysis", scheduleHandler.GetAnalysis)
			schedules.GET("", scheduleHandler.GetAllSchedules)
			schedules.POST("", scheduleHandler.CreateSchedule)
			schedules.PUT("/:id", scheduleHandler.UpdateSchedule)
			schedules.DELETE("/:id", scheduleHandler.DeleteSchedule)
		}

		// Endpoint Profile
		profile := api.Group("/profile")
		{
			profile.GET("", profileHandler.GetProfile)
			profile.POST("", profileHandler.SaveProfile)
			profile.POST("/upload-photo", profileHandler.UploadPhoto)
			profile.DELETE("/photo", profileHandler.DeletePhoto)
		}

		// Endpoint Import KSM
		importKSM := api.Group("/import/ksm")
		{
			importKSM.POST("/preview", importHandler.PreviewKSM)
			importKSM.POST("/save", importHandler.SaveKSM)
		}
	}

	return router
}