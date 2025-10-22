package http

import (
	hnd "github.com/BohdanIpy/trRestApiIntro/internal/http/handler"
	"github.com/gin-gonic/gin"
)

func InitRoutes(h *hnd.Handler) *gin.Engine {
	router := gin.New()

	auth := router.Group("/auth")
	{
		auth.POST("/sign_up", h.SignUp)
		auth.POST("/sign_in", h.SignIn)
	}

	api := router.Group("/api")
	{
		companies := api.Group("/companies")
		companies.GET("/", h.GetCompanies)
		companies.GET("/:id", h.GetCompanyById)
		companies.GET("/find/:company_name", h.GetCompanyByName)
		companies.POST("/", h.CreateCompany)
		companies.DELETE("/:id", h.RemoveCompany)

	}
	return router
}
