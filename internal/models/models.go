package models

import (
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;not null" json:"username"`
	Password string `gorm:"not null" json:"-"`
}

type Project struct {
	gorm.Model
	Title       string         `gorm:"not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	TechStack   pq.StringArray `gorm:"type:text[]" json:"tech_stack"`
	ImageURL    string         `json:"image_url"`
	DemoURL     string         `json:"demo_url"`
	RepoURL     string         `json:"repo_url"`
	IsFeatured  bool           `gorm:"default:false" json:"is_featured"`
}

type Activity struct {
	gorm.Model
	Title       string    `gorm:"not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Type        string    `json:"type"` // e.g., "Post", "Video", "Course"
	Date        time.Time `json:"date"`
	Link        string    `json:"link"`
	ImageURL    string    `json:"image_url"`
}
