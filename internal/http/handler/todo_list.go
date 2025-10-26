package handler

import "github.com/gin-gonic/gin"

func (h *Handler) GetTodoLists(c *gin.Context) {}

func (h *Handler) GetTodoListById(c *gin.Context) {}

func (h *Handler) GetTodoListByName(c *gin.Context) {}

func (h *Handler) GetTodoListByCreatorId(c *gin.Context) {}

func (h *Handler) CreateTodoList(c *gin.Context) {}

func (h *Handler) UpdateTodoList(c *gin.Context) {}

func (h *Handler) DeleteTodoList(c *gin.Context) {}
