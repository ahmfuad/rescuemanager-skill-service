# Skill & Resource Registry Service

**Service 2** - RescueMesh Platform

## Overview

The Skill & Resource Registry Service manages all skills and resources available during disasters. It provides disaster-specific matching capabilities and maintains availability status for all registered capabilities.

## Features

- Skill registration and management
- Resource inventory tracking
- Disaster-type-based filtering
- Geographic radius search
- Availability status management
- Disaster-specific templates
- Trust score integration

## Tech Stack

- **Language**: Go 1.21
- **Framework**: Gin Web Framework
- **Database**: PostgreSQL with array support
- **Cache**: Redis
- **Geospatial**: Haversine distance calculation

## API Endpoints

### Health Check
```
GET /health
```

### Skill Management
```
GET    /api/skills?disasterType=flood&location=28.6,77.2&radius=10
GET    /api/skills/:skillId
POST   /api/skills
PUT    /api/skills/:skillId/availability
```

### Resource Management
```
GET    /api/resources?disasterType=flood&location=28.6,77.2&radius=10
GET    /api/resources/:resourceId
POST   /api/resources
PUT    /api/resources/:resourceId/availability
```

### Disaster Templates
```
GET    /api/disaster-templates/:disasterType
```

## Skill Types

- `boat_operator` - For flood/tsunami
- `medical` / `paramedic` - All disasters
- `rescue` - Earthquake/landslide
- `firefighter` - Fire disasters
- `structural_engineer` - Earthquake
- `swimmer` - Water-related disasters
- `shelter_manager` - Cyclone
- `logistics` - All disasters

## Resource Types

- `boat` - Watercraft for flood/tsunami
- `medical_kit` - Medical supplies
- `excavator` - Heavy machinery for rescue
- `life_jacket` - Water safety
- `tent` - Emergency shelter
- `fire_extinguisher` - Fire safety
- `water_tanker` - Water supply

## Database Schema

```sql
skills (
  skill_id VARCHAR(255) PRIMARY KEY,
  user_id VARCHAR(255),
  skill_type VARCHAR(100),
  skill_name VARCHAR(255),
  certification_level VARCHAR(50),
  verified BOOLEAN,
  latitude, longitude DECIMAL,
  availability VARCHAR(20),
  trust_score DECIMAL(3,2),
  disaster_types TEXT[]
)

resources (
  resource_id VARCHAR(255) PRIMARY KEY,
  user_id VARCHAR(255),
  resource_type VARCHAR(100),
  resource_name VARCHAR(255),
  quantity INT,
  latitude, longitude DECIMAL,
  availability VARCHAR(20),
  disaster_types TEXT[]
)
```

## Disaster Templates

The service provides pre-configured templates for each disaster type:

**Flood**: boat_operator, swimmer, medical + boat, life_jacket
**Earthquake**: rescue, structural_engineer, medical + excavator, rescue_tools
**Fire**: firefighter, electrician + fire_extinguisher, water_tanker
**Tsunami**: rescue_diver, medical + boat, diving_equipment
**Cyclone**: shelter_manager, logistics + tent, food, water
**Landslide**: rescue, heavy_equipment_operator + excavator

## Environment Variables

```env
PORT=3002
DB_HOST=localhost
DB_PORT=5432
DB_NAME=rescuemesh_skills
DB_USER=postgres
DB_PASSWORD=postgres
REDIS_HOST=localhost
REDIS_PORT=6379
RABBITMQ_URL=amqp://admin:admin@localhost:5672
```

## Running Locally

```bash
# Install dependencies
go mod download

# Run the service
go run main.go
```

## Running with Docker

```bash
docker build -t rescuemesh-skill-service .
docker run -p 3002:3002 rescuemesh-skill-service
```

## Sample API Usage

### Query Skills for Flood
```bash
curl "http://localhost:3002/api/skills?disasterType=flood&location=28.6139,77.2090&radius=10"
```

### Get Disaster Template
```bash
curl http://localhost:3002/api/disaster-templates/flood
```

### Update Skill Availability
```bash
curl -X PUT http://localhost:3002/api/skills/skill-001/availability \
  -H "Content-Type: application/json" \
  -d '{"availability": "busy"}'
```

## Integration Points

This service is consumed by:
- SOS Service (to understand required skills)
- Matching Service (to find available skills/resources)
- Disaster Event Service (to assess response capability)

## Distance Calculation

Uses Haversine formula to calculate great-circle distances between coordinates, enabling accurate radius-based queries.

## License

Part of the RescueMesh platform - Hackathon Project
