package model

import "gorm.io/gorm"

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
}

type Memomessage struct {
	gorm.Model
	UserID  uint   `gorm:"not null"`
	Title   string `gorm:"not null" json:"title"`
	Context string `gorm:"not null" json:"context"`
	View    int    `gorm:"default:0"`
	Status  int    `gorm:"default:1"` // 1 for active, 0 for deleted
}

type MemomessageResponse struct {
	status int
	msg    string
	data   struct {
		items []Memomessage `json:"items"`
		total int64
	}
}
