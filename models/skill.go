package models

import "time"

type Skill struct {
	SkillID            string    `json:"skillId"`
	UserID             string    `json:"userId"`
	SkillType          string    `json:"skillType"`
	SkillName          string    `json:"skillName"`
	CertificationLevel string    `json:"certificationLevel"`
	Verified           bool      `json:"verified"`
	Location           Location  `json:"location"`
	Availability       string    `json:"availability"`
	TrustScore         float64   `json:"trustScore"`
	DisasterTypes      []string  `json:"disasterTypes,omitempty"`
	CreatedAt          time.Time `json:"createdAt,omitempty"`
	UpdatedAt          time.Time `json:"updatedAt,omitempty"`
}

type Resource struct {
	ResourceID    string    `json:"resourceId"`
	UserID        string    `json:"userId"`
	ResourceType  string    `json:"resourceType"`
	ResourceName  string    `json:"resourceName"`
	Quantity      int       `json:"quantity"`
	Location      Location  `json:"location"`
	Availability  string    `json:"availability"`
	DisasterTypes []string  `json:"disasterTypes,omitempty"`
	CreatedAt     time.Time `json:"createdAt,omitempty"`
	UpdatedAt     time.Time `json:"updatedAt,omitempty"`
}

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type SkillQueryResponse struct {
	Skills []Skill `json:"skills"`
}

type ResourceQueryResponse struct {
	Resources []Resource `json:"resources"`
}

type AvailabilityUpdate struct {
	Availability string `json:"availability" binding:"required,oneof=available busy unavailable in-use"`
}
