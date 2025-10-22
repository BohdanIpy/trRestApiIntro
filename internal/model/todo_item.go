package model

import "time"

type TodoItem struct {
	ID                 int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Title              string    `json:"title" gorm:"type:varchar(255);not null"`
	Description        string    `json:"description" gorm:"type:text"`
	Done               bool      `json:"done" gorm:"type:boolean;not null;default:false"`
	ListID             int       `json:"list_id" gorm:"not null"`
	TodoList           TodoList  `json:"_" gorm:"foreignKey:ListID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Deadline           time.Time `json:"deadline" gorm:"not null"`
	Optional           bool      `json:"optional" gorm:"type:boolean;not null;default:false"`
	AssignedEmployeeID int       `json:"assigned_employee_id" gorm:"not null"`
	AssignedEmployee   Employee  `json:"-" gorm:"foreignKey:AssignedEmployeeID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
