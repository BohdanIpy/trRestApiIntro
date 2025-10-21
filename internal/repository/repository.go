package repository

type Authorization interface {
}

type ToDoList interface {
}

type ToDoItem interface {
}

type Repository struct {
	Authorization Authorization
	ToDoList      ToDoList
	ToDoItem      ToDoItem
}

func NewRepository() *Repository {
	return &Repository{}
}
