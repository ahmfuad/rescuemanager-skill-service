package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"rescuemesh-skill-service/config"
	"rescuemesh-skill-service/models"
)

func InitDB(cfg *config.Config) *sql.DB {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Connected to PostgreSQL database")

	// Create tables
	createTables(db)

	return db
}

func createTables(db *sql.DB) {
	schema := `
	CREATE TABLE IF NOT EXISTS skills (
		skill_id VARCHAR(255) PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		skill_type VARCHAR(100) NOT NULL,
		skill_name VARCHAR(255) NOT NULL,
		certification_level VARCHAR(50) CHECK (certification_level IN ('beginner', 'intermediate', 'expert')),
		verified BOOLEAN DEFAULT false,
		latitude DECIMAL(10, 8),
		longitude DECIMAL(11, 8),
		availability VARCHAR(20) DEFAULT 'available' CHECK (availability IN ('available', 'busy', 'unavailable')),
		trust_score DECIMAL(3, 2) DEFAULT 5.0,
		disaster_types TEXT[], 
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS resources (
		resource_id VARCHAR(255) PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		resource_type VARCHAR(100) NOT NULL,
		resource_name VARCHAR(255) NOT NULL,
		quantity INT DEFAULT 1,
		latitude DECIMAL(10, 8),
		longitude DECIMAL(11, 8),
		availability VARCHAR(20) DEFAULT 'available' CHECK (availability IN ('available', 'in-use', 'unavailable')),
		disaster_types TEXT[],
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_skills_location ON skills(latitude, longitude);
	CREATE INDEX IF NOT EXISTS idx_skills_type ON skills(skill_type);
	CREATE INDEX IF NOT EXISTS idx_skills_availability ON skills(availability);
	CREATE INDEX IF NOT EXISTS idx_skills_user ON skills(user_id);
	
	CREATE INDEX IF NOT EXISTS idx_resources_location ON resources(latitude, longitude);
	CREATE INDEX IF NOT EXISTS idx_resources_type ON resources(resource_type);
	CREATE INDEX IF NOT EXISTS idx_resources_availability ON resources(availability);
	CREATE INDEX IF NOT EXISTS idx_resources_user ON resources(user_id);
	`

	if _, err := db.Exec(schema); err != nil {
		log.Fatalf("Failed to create tables: %v", err)
	}

	log.Println("Database tables created successfully")

	// Insert sample data
	insertSampleData(db)
}

func insertSampleData(db *sql.DB) {
	// Sample skills
	sampleSkills := []models.Skill{
		{
			SkillID:            "skill-001",
			UserID:             "user-001",
			SkillType:          "boat_operator",
			SkillName:          "Boat Operator",
			CertificationLevel: "expert",
			Verified:           true,
			Location: models.Location{
				Latitude:  28.6139,
				Longitude: 77.2090,
			},
			Availability:   "available",
			TrustScore:     8.5,
			DisasterTypes:  []string{"flood", "tsunami"},
		},
		{
			SkillID:            "skill-002",
			UserID:             "user-001",
			SkillType:          "medical",
			SkillName:          "Paramedic",
			CertificationLevel: "expert",
			Verified:           true,
			Location: models.Location{
				Latitude:  28.6139,
				Longitude: 77.2090,
			},
			Availability:   "available",
			TrustScore:     9.0,
			DisasterTypes:  []string{"flood", "earthquake", "fire", "cyclone"},
		},
		{
			SkillID:            "skill-003",
			UserID:             "user-002",
			SkillType:          "rescue",
			SkillName:          "Rescue Specialist",
			CertificationLevel: "intermediate",
			Verified:           false,
			Location: models.Location{
				Latitude:  28.6200,
				Longitude: 77.2100,
			},
			Availability:   "available",
			TrustScore:     7.0,
			DisasterTypes:  []string{"earthquake", "landslide"},
		},
	}

	for _, skill := range sampleSkills {
		query := `
		INSERT INTO skills (skill_id, user_id, skill_type, skill_name, certification_level, 
		                    verified, latitude, longitude, availability, trust_score, disaster_types)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (skill_id) DO NOTHING
		`
		_, err := db.Exec(query, skill.SkillID, skill.UserID, skill.SkillType, skill.SkillName,
			skill.CertificationLevel, skill.Verified, skill.Location.Latitude, skill.Location.Longitude,
			skill.Availability, skill.TrustScore, skill.DisasterTypes)
		if err != nil {
			log.Printf("Failed to insert sample skill %s: %v", skill.SkillID, err)
		}
	}

	// Sample resources
	sampleResources := []models.Resource{
		{
			ResourceID:   "res-001",
			UserID:       "user-001",
			ResourceType: "boat",
			ResourceName: "Rescue Boat",
			Quantity:     2,
			Location: models.Location{
				Latitude:  28.6139,
				Longitude: 77.2090,
			},
			Availability:  "available",
			DisasterTypes: []string{"flood", "tsunami"},
		},
		{
			ResourceID:   "res-002",
			UserID:       "user-003",
			ResourceType: "medical_kit",
			ResourceName: "First Aid Kit",
			Quantity:     10,
			Location: models.Location{
				Latitude:  28.6150,
				Longitude: 77.2080,
			},
			Availability:  "available",
			DisasterTypes: []string{"flood", "earthquake", "fire", "cyclone"},
		},
	}

	for _, resource := range sampleResources {
		query := `
		INSERT INTO resources (resource_id, user_id, resource_type, resource_name, quantity,
		                       latitude, longitude, availability, disaster_types)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (resource_id) DO NOTHING
		`
		_, err := db.Exec(query, resource.ResourceID, resource.UserID, resource.ResourceType,
			resource.ResourceName, resource.Quantity, resource.Location.Latitude,
			resource.Location.Longitude, resource.Availability, resource.DisasterTypes)
		if err != nil {
			log.Printf("Failed to insert sample resource %s: %v", resource.ResourceID, err)
		}
	}

	log.Println("Sample skills and resources inserted")
}

func CloseDB(db *sql.DB) {
	if err := db.Close(); err != nil {
		log.Printf("Error closing database: %v", err)
	}
}
