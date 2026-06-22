package models

import "time"

type Todo struct {
    ID           uint      `json:"id" gorm:"primaryKey"`
    Title        string    `json:"title" gorm:"not null"`
    Description  string    `json:"description"`
    ScheduleTime string    `json:"schedule_time"`
    ScheduleDate *string   `json:"schedule_date"`
    IsRecurring  bool      `json:"is_recurring" gorm:"default:false"`
    IsCompleted  bool      `json:"is_completed" gorm:"default:false"`
    IsNotified   bool      `json:"is_notified" gorm:"default:false"`
    IsExpired    bool      `json:"is_expired" gorm:"default:false"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`

}