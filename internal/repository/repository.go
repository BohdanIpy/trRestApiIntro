package repository

import (
	"gorm.io/gorm"
)

type Authorization interface {
}

type Company interface {
}

type Departament interface {
}

type DepartamentTask interface {
}

type Employee interface {
}

type EmployeeOfDepartament interface {
}

type Log interface {
}

type Role interface {
}

type TodoItem interface {
}

type TodoList interface {
}

type Repository struct {
	Authorization         Authorization
	Company               Company
	Departament           Departament
	DepartamentTask       DepartamentTask
	Employee              Employee
	EmployeeOfDepartament EmployeeOfDepartament
	Log                   Log
	Role                  Role
	TodoItem              TodoItem
	TodoList              TodoList
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{}
}
