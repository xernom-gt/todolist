package models

import "time"

type NotificationLog struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	TodoID    uint      `json:"todo_id" gorm:"not null"`
	Todo      Todo      `json:"todo" gorm:"foreignKey:TodoID"`
	SentAt    time.Time `json:"sent_at"`
	Status    string    `json:"status" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"gorm:"autoCreateTime"`
		
}
