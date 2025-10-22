package model

type Departament struct {
	ID        int      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string   `json:"name" gorm:"type:varchar(255);not null;unique"`
	ChiefID   int      `json:"chief_id" gorm:"not null"` // foreign key not null
	Chief     Employee `json:"-" gorm:"foreignKey:ChiefID;references:ID;constraint:OnUpdate:CASCADE"`
	CompanyID int      `json:"company_id" gorm:"not null"` // foreign key not null
	Company   Company  `json:"-" gorm:"foreignKey:CompanyID;references:ID; constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
