package service

import "github.com/BohdanIpy/trRestApiIntro/internal/repository"

type Authorization interface {
}

type ToDoList interface {
}

type ToDoItem interface {
}

type Service struct {
	Authorization Authorization
	ToDoList      ToDoList
	ToDoItem      ToDoItem
}

func NewService(repo *repository.Repository) *Service {
	return &Service{}
}
