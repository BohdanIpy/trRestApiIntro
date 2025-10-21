package model

type ToDoList struct {
	Id          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	UserId      int64  `json:"user_id"`
}
