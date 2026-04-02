package model

import "gorm.io/gorm"

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"type:varchar(255);not null" json:"password"`
}

type Memomessage struct {
	gorm.Model
	UserID  uint   `gorm:"not null"`
	Title   string `gorm:"not null" json:"title"`
	Context string `gorm:"not null" json:"context"`
	View    int    `gorm:"default:0"`
	Status  int    `gorm:"default:1"` // 1 for active, 0 for deleted
}

// MemomessageResponse 用于 API 返回的结构体
type MemomessageResponse struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Context   string `json:"context"`
	View      int    `json:"view"`
	Status    int    `json:"status"`
	CreatedAt int64  `json:"created_at"`
	StartTime int    `json:"start_time"`
	EndTime   int    `json:"end_time"`
}
