package controller
import(
	"github.com/gin-gonic/gin"
	"library_system/service"
	"time"
	"library_system/model"
	
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		sid,err := c.Cookie(service.Cookie)
		if err != nil {
			c.JSON(401,gin.H{
				"message" : "请先登录",
			})
			c.Abort()
			return
		}
		session,exists :=service.Sessions[sid]
		if !exists {
			c.JSON(400,gin.H{
				"message" : "登录状态失效",
			})
			c.Abort()
			return
		}
		if time.Now().After(session.ExpireAt) {
			c.JSON(401,gin.H{
				"message" : "登录已过期",
			})
			c.Abort()
			return
		}
		var user model.User
		err = c.ShouldBindJSON(&user)
	    if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		})
		return
	}
	    if user.Role != "admin" {
			c.JSON(403,gin.H{
			"message" : "用户无权限",
		})
		return
		}
        err = service.CheckIsAdmin(user)
		if err != nil {
			c.JSON(500,gin.H{
			"message" : "数据库连接有问题",
		})
		return
		}
	}
}