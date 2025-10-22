package model

import "time"

type TodoList struct {
	ID          int       `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"type:varchar(255);not null;unique"`
	Description string    `json:"description" gorm:"type:text"`
	Status      bool      `json:"status" gorm:"default:false"`
	Deadline    time.Time `json:"deadline"`
	CreatorID   int       `json:"creator_id" gorm:"not null"`
	Creator     Employee  `json:"-" gorm:"foreignKey:CreatorID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}
