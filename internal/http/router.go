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
		lists := api.Group("/lists")
		{
			lists.POST("/", h.CreateList)
			lists.GET("/", h.GetLists)
			lists.GET("/:id", h.GetListById)
			lists.DELETE("/:id", h.DeleteList)
			lists.PATCH("/:id", h.PatchList)
			items := lists.Group(":id/items")
			{
				items.POST("/", h.CreateItem)
				items.GET("/", h.GetItems)
				items.GET("/:item_id", h.GetItemById)
				items.DELETE("/:item_id", h.DeleteItem)
				items.PATCH("/:item_id", h.PatchItem)
			}
		}
	}
	return router
}
