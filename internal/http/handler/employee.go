package handler

import "github.com/gin-gonic/gin"

func (h *Handler) GetEmployees(c *gin.Context) {}

func (h *Handler) GetEmployeeById(c *gin.Context) {}

func (h *Handler) GetEmployeeByName(c *gin.Context) {}

func (h *Handler) GetEmployeeByUsername(c *gin.Context) {}

func (h *Handler) GetEmployeesByBossId(c *gin.Context) {}

func (h *Handler) GetEmployeesByRoleId(c *gin.Context) {}

func (h *Handler) CreateEmployee(c *gin.Context) {}

func (h *Handler) UpdateEmployee(c *gin.Context) {}

func (h *Handler) RemoveEmployee(c *gin.Context) {}
