package router

import (
	"kakeibo-backend/controller"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/transactions", controller.GetTransactions)

	return r
}
