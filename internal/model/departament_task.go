package model

type DepartamentTask struct {
	ID            int         `json:"id" gorm:"primaryKey;autoIncrement"`
	DepartamentID int         `json:"departament_id"`
	Departament   Departament `json:"departament" gorm:"foreignKey:DepartamentID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	TodoListID    int         `json:"todo_list_id"`
	TodoList      TodoList    `json:"todo_list" gorm:"foreignKey:TodoListID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}
