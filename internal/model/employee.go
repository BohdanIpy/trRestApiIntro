package model

type Employee struct {
	ID           int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Name         string    `json:"name" gorm:"size:255;not null"`
	Username     string    `json:"username" gorm:"unique;not null"`
	PasswordHash string    `json:"-" gorm:"size:255;not null"` // "-" hides the data
	RoleID       int       `json:"role_id" gorm:"not null"`    // foreign key not null
	Role         Role      `json:"-" gorm:"foreignKey:RoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	BossID       *int      `json:"boss_id"`
	Boss         *Employee `json:"-" gorm:"foreignKey:BossID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
