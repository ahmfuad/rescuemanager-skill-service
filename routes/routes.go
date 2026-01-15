package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"rescuemesh-skill-service/handlers"
)

func SetupRoutes(router *gin.Engine, db *sql.DB, redisClient *redis.Client) {
	api := router.Group("/api")
	{
		// Skill routes
		api.GET("/skills", handlers.GetSkills(db, redisClient))
		api.GET("/skills/:skillId", handlers.GetSkillByID(db, redisClient))
		api.POST("/skills", handlers.CreateSkill(db, redisClient))
		api.PUT("/skills/:skillId/availability", handlers.UpdateSkillAvailability(db, redisClient))

		// Resource routes
		api.GET("/resources", handlers.GetResources(db, redisClient))
		api.GET("/resources/:resourceId", handlers.GetResourceByID(db, redisClient))
		api.POST("/resources", handlers.CreateResource(db, redisClient))
		api.PUT("/resources/:resourceId/availability", handlers.UpdateResourceAvailability(db, redisClient))

		// Disaster-specific templates
		api.GET("/disaster-templates/:disasterType", handlers.GetDisasterTemplate(db, redisClient))
	}
}
