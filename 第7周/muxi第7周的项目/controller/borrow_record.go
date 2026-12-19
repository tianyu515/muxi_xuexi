package controller
import(
	"github.com/gin-gonic/gin"
	"library_system/service"
	"library_system/model"
)

//借书 
var book model.Book
var user model.Users
func BorrowBook(c *gin.Context) {
	err := c.ShouldBindJSON(&user)
	if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		}) 
		return
	}
	err = c.ShouldBindJSON(&book)
	if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		}) 
		return
	}
	err = service.BorrowBook(user,book)
	switch err {
	case nil :
		c.JSON(200,gin.H{
			"message" : "借书成功",
		})
	case service.ErrBookEmpty,service.ErrUserNameEmpty:
		c.JSON(400,gin.H{
			"message" : err.Error(),
		})
	default :
	    c.JSON(500,gin.H{
			"message" : "数据库连接失败",
		})

	}
}

//还书
func ReturnBook(c *gin.Context) {
	err := c.ShouldBindJSON(&user)
	if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		}) 
		return
	}
	err = c.ShouldBindJSON(&book)
	if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		}) 
		return
	}
	err = service.ReturnBook(user,book)
	switch err {
	case nil :
		c.JSON(200,gin.H{
			"message" : "还书成功",
		})
	case service.ErrBookEmpty,service.ErrUserNameEmpty:
		c.JSON(400,gin.H{
			"message" : err.Error(),
		})
	default :
	    c.JSON(500,gin.H{
			"message" : "数据库连接失败",
		})

	}
}

