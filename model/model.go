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
	title   string `gorm:"not null"`
	context string `gorm:"not null"`
	view    int    `gorm:"default:0"`
	status  int    `gorm:"default:1"` // 1 for active, 0 for deleted
}
