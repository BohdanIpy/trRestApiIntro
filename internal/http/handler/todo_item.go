package handler

import "github.com/gin-gonic/gin"

func (h *Handler) GetTodoItems(c *gin.Context) {}

func (h *Handler) GetTodoItemById(c *gin.Context) {}

func (h *Handler) GetTodoItemsByListId(c *gin.Context) {}

func (h *Handler) GetTodoItemsByEmployeeId(c *gin.Context) {}

func (h *Handler) CreateTodoItem(c *gin.Context) {}

func (h *Handler) UpdateTodoItem(c *gin.Context) {}

func (h *Handler) DeleteTodoItem(c *gin.Context) {}
