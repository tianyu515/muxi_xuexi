package controller

import (
	"library_system/service"
    //"fmt"
	"github.com/gin-gonic/gin"
)
var req service.RegisterRecord

//注册
func Register(c *gin.Context) {
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		})
		return
	}
	req.Username,err = service.Register(req)
	if err != nil {
		c.JSON(500,gin.H{
			"message" : err,
		})
	}
	c.JSON(200,gin.H{
		"message" : "注册成功",
		"username" : req.Username,
	})
}

//登录
func Login(c *gin.Context) {
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		})
		return
	}
	sid,err := service.GenerateID()
	if err != nil {
		c.JSON(500,gin.H{
			"message" : "随机数生成错误",
		})
	}
	c.SetCookie(
		service.Cookie,
		sid,
		7200,
		"/",
		"",
		false,
		true,
    )
	c.JSON(200,gin.H{
		"message" : "登录成功",
	})
    
}