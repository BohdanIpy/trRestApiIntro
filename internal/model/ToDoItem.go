package model

type ToDoItem struct {
	Id          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
	ToDoListId  int64  `json:"todo_list_id"`
}
