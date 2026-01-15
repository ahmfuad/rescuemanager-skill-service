package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"rescuemesh-skill-service/models"
)

func GetSkills(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		disasterType := c.Query("disasterType")
		location := c.Query("location")
		radiusStr := c.DefaultQuery("radius", "10")

		radius, err := strconv.ParseFloat(radiusStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid radius"})
			return
		}

		var latitude, longitude float64
		if location != "" {
			coords := strings.Split(location, ",")
			if len(coords) == 2 {
				latitude, _ = strconv.ParseFloat(strings.TrimSpace(coords[0]), 64)
				longitude, _ = strconv.ParseFloat(strings.TrimSpace(coords[1]), 64)
			}
		}

		query := `
			SELECT skill_id, user_id, skill_type, skill_name, certification_level, 
			       verified, latitude, longitude, availability, trust_score, disaster_types
			FROM skills
			WHERE availability = 'available'
		`
		args := []interface{}{}
		argPos := 1

		if disasterType != "" {
			query += fmt.Sprintf(" AND $%d = ANY(disaster_types)", argPos)
			args = append(args, disasterType)
			argPos++
		}

		rows, err := db.Query(query, args...)
		if err != nil {
			log.Printf("Database error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		defer rows.Close()

		skills := []models.Skill{}
		for rows.Next() {
			var skill models.Skill
			var disasterTypes pq.StringArray
			err := rows.Scan(
				&skill.SkillID, &skill.UserID, &skill.SkillType, &skill.SkillName,
				&skill.CertificationLevel, &skill.Verified, &skill.Location.Latitude,
				&skill.Location.Longitude, &skill.Availability, &skill.TrustScore,
				&disasterTypes,
			)
			if err != nil {
				log.Printf("Scan error: %v", err)
				continue
			}
			skill.DisasterTypes = disasterTypes

			// Filter by distance if location is provided
			if location != "" {
				distance := calculateDistance(latitude, longitude, skill.Location.Latitude, skill.Location.Longitude)
				if distance > radius {
					continue
				}
			}

			skills = append(skills, skill)
		}

		c.JSON(http.StatusOK, models.SkillQueryResponse{Skills: skills})
	}
}

func GetSkillByID(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		skillID := c.Param("skillId")

		var skill models.Skill
		var disasterTypes pq.StringArray
		query := `
			SELECT skill_id, user_id, skill_type, skill_name, certification_level, 
			       verified, latitude, longitude, availability, trust_score, disaster_types
			FROM skills WHERE skill_id = $1
		`
		err := db.QueryRow(query, skillID).Scan(
			&skill.SkillID, &skill.UserID, &skill.SkillType, &skill.SkillName,
			&skill.CertificationLevel, &skill.Verified, &skill.Location.Latitude,
			&skill.Location.Longitude, &skill.Availability, &skill.TrustScore,
			&disasterTypes,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Skill not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		skill.DisasterTypes = disasterTypes
		c.JSON(http.StatusOK, skill)
	}
}

func CreateSkill(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var skill models.Skill
		if err := c.ShouldBindJSON(&skill); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		query := `
			INSERT INTO skills (skill_id, user_id, skill_type, skill_name, certification_level,
			                    verified, latitude, longitude, availability, trust_score, disaster_types)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			RETURNING created_at, updated_at
		`
		err := db.QueryRow(query, skill.SkillID, skill.UserID, skill.SkillType, skill.SkillName,
			skill.CertificationLevel, skill.Verified, skill.Location.Latitude, skill.Location.Longitude,
			skill.Availability, skill.TrustScore, pq.Array(skill.DisasterTypes)).
			Scan(&skill.CreatedAt, &skill.UpdatedAt)

		if err != nil {
			log.Printf("Insert error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create skill"})
			return
		}

		c.JSON(http.StatusCreated, skill)
	}
}

func UpdateSkillAvailability(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		skillID := c.Param("skillId")
		var update models.AvailabilityUpdate

		if err := c.ShouldBindJSON(&update); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		query := `UPDATE skills SET availability = $1, updated_at = CURRENT_TIMESTAMP WHERE skill_id = $2`
		result, err := db.Exec(query, update.Availability, skillID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update availability"})
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Skill not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Availability updated successfully"})
	}
}

func GetResources(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		disasterType := c.Query("disasterType")
		location := c.Query("location")
		radiusStr := c.DefaultQuery("radius", "10")

		radius, err := strconv.ParseFloat(radiusStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid radius"})
			return
		}

		var latitude, longitude float64
		if location != "" {
			coords := strings.Split(location, ",")
			if len(coords) == 2 {
				latitude, _ = strconv.ParseFloat(strings.TrimSpace(coords[0]), 64)
				longitude, _ = strconv.ParseFloat(strings.TrimSpace(coords[1]), 64)
			}
		}

		query := `
			SELECT resource_id, user_id, resource_type, resource_name, quantity,
			       latitude, longitude, availability, disaster_types
			FROM resources
			WHERE availability = 'available'
		`
		args := []interface{}{}
		argPos := 1

		if disasterType != "" {
			query += fmt.Sprintf(" AND $%d = ANY(disaster_types)", argPos)
			args = append(args, disasterType)
			argPos++
		}

		rows, err := db.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		defer rows.Close()

		resources := []models.Resource{}
		for rows.Next() {
			var resource models.Resource
			var disasterTypes pq.StringArray
			err := rows.Scan(
				&resource.ResourceID, &resource.UserID, &resource.ResourceType,
				&resource.ResourceName, &resource.Quantity, &resource.Location.Latitude,
				&resource.Location.Longitude, &resource.Availability, &disasterTypes,
			)
			if err != nil {
				continue
			}
			resource.DisasterTypes = disasterTypes

			// Filter by distance if location is provided
			if location != "" {
				distance := calculateDistance(latitude, longitude, resource.Location.Latitude, resource.Location.Longitude)
				if distance > radius {
					continue
				}
			}

			resources = append(resources, resource)
		}

		c.JSON(http.StatusOK, models.ResourceQueryResponse{Resources: resources})
	}
}

func GetResourceByID(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		resourceID := c.Param("resourceId")

		var resource models.Resource
		var disasterTypes pq.StringArray
		query := `
			SELECT resource_id, user_id, resource_type, resource_name, quantity,
			       latitude, longitude, availability, disaster_types
			FROM resources WHERE resource_id = $1
		`
		err := db.QueryRow(query, resourceID).Scan(
			&resource.ResourceID, &resource.UserID, &resource.ResourceType,
			&resource.ResourceName, &resource.Quantity, &resource.Location.Latitude,
			&resource.Location.Longitude, &resource.Availability, &disasterTypes,
		)

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Resource not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		resource.DisasterTypes = disasterTypes
		c.JSON(http.StatusOK, resource)
	}
}

func CreateResource(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var resource models.Resource
		if err := c.ShouldBindJSON(&resource); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		query := `
			INSERT INTO resources (resource_id, user_id, resource_type, resource_name, quantity,
			                       latitude, longitude, availability, disaster_types)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING created_at, updated_at
		`
		err := db.QueryRow(query, resource.ResourceID, resource.UserID, resource.ResourceType,
			resource.ResourceName, resource.Quantity, resource.Location.Latitude,
			resource.Location.Longitude, resource.Availability, pq.Array(resource.DisasterTypes)).
			Scan(&resource.CreatedAt, &resource.UpdatedAt)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create resource"})
			return
		}

		c.JSON(http.StatusCreated, resource)
	}
}

func UpdateResourceAvailability(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		resourceID := c.Param("resourceId")
		var update models.AvailabilityUpdate

		if err := c.ShouldBindJSON(&update); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}

		query := `UPDATE resources SET availability = $1, updated_at = CURRENT_TIMESTAMP WHERE resource_id = $2`
		result, err := db.Exec(query, update.Availability, resourceID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update availability"})
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Resource not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Availability updated successfully"})
	}
}

func GetDisasterTemplate(db *sql.DB, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		disasterType := c.Param("disasterType")
		ctx := context.Background()

		// Try cache first
		cacheKey := fmt.Sprintf("disaster:template:%s", disasterType)
		cached, err := redisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			c.Data(http.StatusOK, "application/json", []byte(cached))
			return
		}

		// Disaster-specific skill templates
		templates := map[string]gin.H{
			"flood": {
				"disasterType": "flood",
				"requiredSkills": []string{"boat_operator", "swimmer", "medical", "rescue"},
				"requiredResources": []string{"boat", "medical_kit", "life_jacket"},
			},
			"earthquake": {
				"disasterType": "earthquake",
				"requiredSkills": []string{"rescue", "structural_engineer", "medical"},
				"requiredResources": []string{"excavator", "medical_kit", "rescue_tools"},
			},
			"cyclone": {
				"disasterType": "cyclone",
				"requiredSkills": []string{"shelter_manager", "logistics", "medical"},
				"requiredResources": []string{"tent", "food", "water", "medical_kit"},
			},
			"fire": {
				"disasterType": "fire",
				"requiredSkills": []string{"firefighter", "electrician", "medical"},
				"requiredResources": []string{"fire_extinguisher", "medical_kit", "water_tanker"},
			},
			"tsunami": {
				"disasterType": "tsunami",
				"requiredSkills": []string{"rescue_diver", "medical", "boat_operator"},
				"requiredResources": []string{"boat", "diving_equipment", "medical_kit"},
			},
			"landslide": {
				"disasterType": "landslide",
				"requiredSkills": []string{"rescue", "heavy_equipment_operator", "medical"},
				"requiredResources": []string{"excavator", "medical_kit", "rescue_tools"},
			},
		}

		template, exists := templates[disasterType]
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "Unknown disaster type"})
			return
		}

		// Cache for 1 hour
		c.JSON(http.StatusOK, template)
	}
}

// Haversine formula to calculate distance between two coordinates
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Earth radius in kilometers

	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}
