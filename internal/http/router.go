package http

import (
	hnd "github.com/BohdanIpy/trRestApiIntro/internal/http/handler"
	"github.com/gin-gonic/gin"
)

func InitRoutes(h *hnd.Handler) *gin.Engine {
	router := gin.New()

	authRoutes(router, h)
	apiRoutes(router, h)

	router.Use(gin.Logger(), gin.Recovery())
	return router
}

func authRoutes(r *gin.Engine, h *hnd.Handler) {
	auth := r.Group("/auth")
	{
		auth.POST("/sign_up", h.SignUp)
		auth.POST("/sign_in", h.SignIn)
	}
}

func apiRoutes(r *gin.Engine, h *hnd.Handler) {
	api := r.Group("/api")
	companyRoutes(api, h)
	logRoutes(api, h)
	departamentRoutes(api, h)
	departamentTodoListRoutes(api, h)
	employeeRoutes(api, h)
	employeeOfDepartmentRoutes(api, h)
	roleRoutes(api, h)
	todoItemRoutes(api, h)
	todoListRoutes(api, h)
}

func companyRoutes(r *gin.RouterGroup, h *hnd.Handler) {
	companies := r.Group("/companies")
	companies.GET("/", h.GetCompanies)
	companies.GET("/:id", h.GetCompanyById)
	companies.GET("/find/:company_name", h.GetCompanyByName)
	companies.POST("/", h.CreateCompany)
	companies.PATCH("/:id", h.UpdateCompany)
	companies.DELETE("/:id", h.RemoveCompany)
}

func logRoutes(r *gin.RouterGroup, h *hnd.Handler) {
	logs := r.Group("/logs")
	logs.GET("/", h.GetLogs)
	logs.GET("/:id", h.GetLogById)
	logs.GET("/time/:time", h.GetLogByTime)
	logs.GET("/log_level/:log_level", h.GetLogByLevel)
	logs.POST("/", h.CreateLog)
}

func departamentRoutes(r *gin.RouterGroup, h *hnd.Handler) {
	departments := r.Group("/departments")
	departments.GET("/", h.GetDepartments)
	departments.GET("/:id", h.GetDepartmentsById)
	departments.GET("/find/:name", h.GetDepartmentByName)
	departments.GET("/find_chief/:id", h.GetDepartmentByChiefId)
	departments.GET("/find_company/:id", h.GetDepartmentByCompanyId)
	departments.POST("/", h.CreateDepartment)
	departments.PATCH("/:id", h.UpdateDepartment)
	departments.DELETE("/:id", h.RemoveDepartament)
}

func departamentTodoListRoutes(r *gin.RouterGroup, h *hnd.Handler) {
	departamentTasklist := r.Group("/departament_tasklist")
	departamentTasklist.GET("/", h.GetDepartmentTask)
	departamentTasklist.GET("/:id", h.GetDepartmentTaskById)
	departamentTasklist.GET("/departament/:id", h.GetDepartmentTaskByDepId)
	departamentTasklist.GET("/todo_list/:id", h.GetDepartmentTaskByTaskId)
	departamentTasklist.POST("/", h.CreateDepartmentTask)
	departamentTasklist.PATCH("/:id", h.UpdateDepartmentTask)
	departamentTasklist.DELETE("/:id", h.RemoveDepartmentTask)
}

func employeeRoutes(r *gin.RouterGroup, h *hnd.Handler) {
	employees := r.Group("/employees")
	employees.GET("/", h.GetEmployees)
	employees.GET("/:id", h.GetEmployeeById)
	employees.GET("/name/:name", h.GetEmployeeByName)
	employees.GET("/username/:username", h.GetEmployeeByUsername)
	employees.GET("/boss_id/:id", h.GetEmployeesByBossId)
	employees.GET("/role/:id", h.GetEmployeesByRoleId)
	employees.POST("/", h.CreateEmployee)
	employees.PATCH("/:id", h.UpdateEmployee)
	employees.DELETE("/:id", h.RemoveEmployee)
}

func employeeOfDepartmentRoutes(r *gin.RouterGroup, h *hnd.Handler) {
	employeesOfDepartament := r.Group("/employees_of_departament")
	employeesOfDepartament.GET("/", h.GetEmployeeOfDepartment)
	employeesOfDepartament.GET("/employee/:id", h.GetEmployeeOfDepartmentByEmployeeId)
	employeesOfDepartament.GET("/departament/:id", h.GetEmployeeOfDepartmentByDepartamentId)
	employeesOfDepartament.POST("/", h.CreateEmployeeOfDepartament)
	employeesOfDepartament.PATCH("/:id", h.UpdateEmployeeOfDepartament)
	employeesOfDepartament.DELETE("/:id", h.RemoveEmployeeOfDepartament)
}

func roleRoutes(r *gin.RouterGroup, h *hnd.Handler) {
	roles := r.Group("/roles")
	roles.GET("/", h.GetRoles)
	roles.GET("/:id", h.GetRoleById)
	roles.GET("/name/:name", h.GetRoleByName)
	roles.GET("/access_level/:level", h.GetRolesByLevel)
	roles.POST("/", h.CreateRole)
	roles.PATCH("/:id", h.UpdateRole)
	roles.DELETE("/:id", h.DeleteRole)
}

func todoItemRoutes(r *gin.RouterGroup, h *hnd.Handler) {
	todoItems := r.Group("/todo_items")
	todoItems.GET("/", h.GetTodoItems)
	todoItems.GET("/:id", h.GetTodoItemById)
	todoItems.GET("/list/:id", h.GetTodoItemsByListId)
	todoItems.GET("/employee/:id", h.GetTodoItemsByEmployeeId)
	todoItems.POST("/", h.CreateTodoItem)
	todoItems.PATCH("/:id", h.UpdateTodoItem)
	todoItems.DELETE("/:id", h.DeleteTodoItem)
}

func todoListRoutes(r *gin.RouterGroup, h *hnd.Handler) {
	todoLists := r.Group("/todo_lists")
	todoLists.GET("/", h.GetTodoLists)
	todoLists.GET("/:id", h.GetTodoListById)
	todoLists.GET("/title/:title", h.GetTodoListByName)
	todoLists.GET("/creator/:id", h.GetTodoListByCreatorId)
	todoLists.POST("/", h.CreateTodoList)
	todoLists.PATCH("/:id", h.UpdateTodoList)
	todoLists.DELETE("/:id", h.DeleteTodoList)
}
