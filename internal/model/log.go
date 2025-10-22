package model

import "time"

type Log struct {
	ID       string    `json:"id" gorm:"type:char(36);primaryKey"`
	LogLevel int16     `json:"log_level" gorm:"not null"`
	Message  string    `json:"message" gorm:"type:varchar(255);not null"`
	Time     time.Time `json:"time" gorm:"not null"`
}
