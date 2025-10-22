package model

type EmployeeOfDepartament struct {
	ID            int         `json:"id" gorm:"primaryKey;autoIncrement"`
	DepartamentID int         `json:"departament_id"`
	Departament   Departament `json:"departament" gorm:"foreignKey:DepartamentID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	EmployeeID    int         `json:"employee_id"`
	Employee      Employee    `json:"employee" gorm:"foreignKey:EmployeeID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
