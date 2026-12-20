package router

import (
	"library_system/controller"
	//"library_system/service"

	"github.com/gin-gonic/gin"
)

func Router() *gin.Engine{
	r := gin.Default()
	r.POST("/register",controller.Register)
	r.POST("/login",controller.Login)
	r.POST("/book/create",controller.Create)
	r.GET("book/read",controller.AuthMiddleware(),controller.Read)
	r.DELETE("book/delete",controller.AuthMiddleware(),controller.Delete)
	r.PUT("book/upgrate",controller.AuthMiddleware(),controller.Upgrate)
	r.POST("book/create",controller.AuthMiddleware(),controller.Create)
	r.GET("/borrowbook",controller.BorrowBook)
	r.POST("/returnbook",controller.ReturnBook)
    return r
}