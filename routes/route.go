package routes

import (
	"github/sharmatanikesh/ecommerce/controllers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(incomingRoutes *gin.Engine){
	incomingRoutes.POST("/users/signup",controllers.Signup())
	incomingRoutes.POST("/users/login",controllers.Login())
	incomingRoutes.POST("/admin/addProducts",controllers.ProducutViewerAdmin())
	incomingRoutes.GET("/users/productView",controllers.SearchProduct())
	incomingRoutes.GET("/users/search",controllers.SearchProductByQuery())
}