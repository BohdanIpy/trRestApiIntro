package model

type Role struct {
	ID          int16  `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string `json:"name" gorm:"type:varchar(255);unique;not null"`
	AccessLevel int16  `json:"access_level" gorm:"unique;not null"`
}
