package controller
import(
	"github.com/gin-gonic/gin"
	
	"library_system/service"
	"library_system/model"
)


func Read(c *gin.Context) {
	var book model.Book
	err := c.ShouldBindJSON(&book)
	if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		}) 
		return
	}
	err = service.Read(&book)
	switch err {
	case nil :
		c.JSON(200,gin.H{
			"message" : book,
		})
	case service.ErrBookInfoEmpty :
		c.JSON(400,gin.H{
			"message" : err.Error(),
		})
	default :
	    c.JSON(500,gin.H{
			"message" : "数据库连接失败",
		})

	}
}

func Create(c *gin.Context) {
	var book model.Book
	err := c.ShouldBindJSON(&book)
	if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		}) 
		return
	}
	err = service.Create(&book)
	switch err {
	case nil :
		c.JSON(201,gin.H{
			"message" : "图书添加成功",
		})
	case service.ErrBookInfoEmpty,service.ErrNegativeStock :
		c.JSON(400,gin.H{
			"message" : err.Error(),
		})
	default :
	    c.JSON(500,gin.H{
			"message" : "数据库连接失败",
		})

	}
}

func Upgrate(c *gin.Context) {
	var book model.Book
	err := c.ShouldBindJSON(&book)
	if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		}) 
		return
	}
	err = service.Update(&book)
	switch err {
	case nil :
		c.JSON(201,gin.H{
			"message" : "图书更新成功",
		})
	case service.ErrNegativeStock :
		c.JSON(400,gin.H{
			"message" : err.Error(),
		})
	default :
	    c.JSON(500,gin.H{
			"message" : "数据库连接失败",
		})

	}
}

func Delete(c *gin.Context) {
	var book model.Book
	err := c.ShouldBindJSON(&book)
	if err != nil {
		c.JSON(400,gin.H{
			"message" : "JSON解析错误",
		}) 
		return
	}
	err = service.Delete(&book)
	switch err {
	case nil :
		c.JSON(200,gin.H{
			"message" : "图书删除成功",
		})
	case service.ErrBookInfoEmpty :
		c.JSON(400,gin.H{
			"message" : err.Error(),
		})
	default :
	    c.JSON(500,gin.H{
			"message" : "数据库连接失败",
		})

	}
}