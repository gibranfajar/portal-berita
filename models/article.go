package models

import "time"

type Article struct {
	ID        uint   `gorm:"primary_key"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Author    string `json:"author"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
