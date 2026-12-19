// package main

// import (
// 	"database/sql"
// 	"fmt"
//     "log"
// 	_ "github.com/go-sql-driver/mysql"
// 	"errors"
// )

// func main() {
// 	dsn := "root:<password>@tcp(127.0.0.1:3306)/users?charset=utf8mb4&parseTime=true&loc=Local"
// 	db,err := sql.Open("mysql",dsn)
// 	if err != nil {
// 		fmt.Println("连接池出错",err)
// 		return
// 	}
// 	err = db.Ping()
// 	if err != nil {
// 		log.Fatal("数据库连接失败",err)
// 	}
// 	fmt.Println("数据库连接成功")
// 	// result,err := db.Exec(
// 	// 	"INSERT INTO book (stock,book_name) VALUES(?,?)",
// 	// 	"15",
// 	// 	"我真没想重生啊",
// 	// )
// 	// if err != nil {
// 	// 	log.Println("插入失败",err)
// 	// 	return
// 	// }
// 	// id,err := result.LastInsertId()
// 	// if err != nil {
// 	// 	log.Println("查询id失败",err)
// 	// 	return
// 	// }
// 	// fmt.Printf("新的书：%d",id)
// 	// result1,err := db.Exec(
// 	// 	"UPDATE book SET stock = ? WHERE book_name = ?",
// 	// 	999,
// 	// 	"斗破苍穹",
// 	// )
// 	// if err != nil {
// 	// 	log.Println("更新失败",err)
// 	// 	return
// 	// }
// 	// number,err := result1.RowsAffected()
// 	// if err != nil {
// 	// 	log.Fatal(err)
// 	// }
// 	// fmt.Println("影响的记录数量:",number)
// 	var id int
// 	var stock int
// 	var book_name string
// 	err = db.QueryRow(
// 		"SELECT id,stock,book_name FROM book WHERE id = ?",
// 		3,
// 	).Scan(&id,&stock,&book_name)
// 	if errors.Is(err,sql.ErrNoRows) {
// 		fmt.Println("用户不存在")
// 		return
// 	}
// 	if err != nil {
// 		log.Println("读取失败",err)
// 		return
// 	}
// 	fmt.Println(id,stock,book_name)
// 	rows,err := db.Query(
// 		"SELECT id,stock,book_name FROM book",
// 	)
// 	defer rows.Close()
// 	if err != nil {
// 		log.Println("读取错误",err)
// 		return
// 	}
// 	for rows.Next() {
// 	var id int
// 	var stock int
// 	var book_name string
// 	err = rows.Scan(&id,&stock,&book_name)
// 	if err != nil {
// 		log.Println("放入变量错误",err)
// 		return
// 	}
// 	fmt.Println(id,stock,book_name)
// 	}
// 	if err = rows.Err();err != nil {
// 		log.Fatal(err)
// 	}
// }

//

package main

import (
	
	"os"
	//"database/sql"
	//"errors"
	"log"
    "fmt"
	"gin.go/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// dsn := os.Getenv("mysql_dsn")
	
	// if dsn == "" {
	// 	log.Fatal("dsn未设置")
	// }
	// db,err := gorm.Open(mysql.Open(dsn),&gorm.Config{})
    // if err != nil {
	// 	log.Fatal("连接失败",err)
	// }
	// sqlDB,err := db.DB()
	// if err != nil {
	// 	log.Fatal("获取底层连接池失败",err)
	// }
	// defer sqlDB.Close()
	// err = db.AutoMigrate(
	// 	&model.Book{},
    //     &model.Order{},
	// )
	// if err != nil {
	// log.Fatal("数据表操作错误",err)
	//  }
	//var book []model.Book
	// var book model.Book
    // result := db.Table("book").Take(&book)
	// if errors.Is(result.Error,gorm.ErrRecordNotFound) {
	// 	log.Println("未找到对应图书")
	// }else if result.Error != nil {
	// 	fmt.Println("读取错误")
	// } else {fmt.Println(book.BookName)}
    dsn := os.Getenv("mysql_dsn")
	if dsn == "" {
		fmt.Println("dsn为空")
		return
	}
	db,err :=  gorm.Open(mysql.Open(dsn),&gorm.Config{})
	if err != nil {
		log.Fatal("连接失败",err)
	}
	sqlDB,err := db.DB()
	if err != nil {
		fmt.Println("获取底层连接池失败",err)
		return
	}
	defer sqlDB.Close()
	// err = db.AutoMigrate(&model.Book{})
	// if err != nil {
	// 	log.Fatal("数据表迁移失败",err)
	// }
	// var book model.Book
	// result := db.Where("id > ?",1).Where("stock < ?",15).Take(&book)
	// if errors.Is(result.Error,gorm.ErrRecordNotFound) {
	// 	fmt.Println("数据记录不存在")
	// } else if result.Error != nil {
	// 	fmt.Println("查询错误")
	// } else {
	// 	fmt.Println(book.BookName)
	// }
    // var book []model.Book
	// result := db.Find(&book)
	// if result.RowsAffected == 0 {
	// 	fmt.Println("数据记录不存在")
	// } else if result.Error != nil {
	//  	fmt.Println("查询错误")
	// } else {fmt.Println(book)}
	// book := model.Book{
	// 	BookName : "武动乾坤",
	// 	Stock : 78,
	// 	Author : "天蚕土豆",
	// }
	// result := db.Create(&book)
	// if result.Error != nil {
	// 	fmt.Println("新增失败",result.Error)
	// 	return
	// } else {fmt.Println("新增成功")}
	

//create和update的学习
	// book := []model.Book{
	// 	{
	// 		BookName : "大时代1994",
	// 		Author : "柳岸花又明",
	// 		Stock : 34,
	// 	},
	// 	{
	// 		BookName : "光之子",
	// 		Author : "唐家三少",
	// 		Stock : 28,
	// 	},
	// }
	// result := db.Create(&book)
	// if result.Error != nil {
	// 	fmt.Println("新增失败",result.Error)
	// 	return
	// } else {fmt.Println("新增成功")}

	// var book model.Book
	// db.First(&book,5)
	// db.Model(&book).Updates(map[string]interface{}{
	// 	"stock" : 66,
	// })
	// fmt.Println(book.Stock)


	// result := db.Model(&model.Book{}).Where("id = ?",4).Update("stock",37)
	// if result.Error != nil {
	// 	fmt.Println("更新失败")
	// 	return
	// }

	// err = db.AutoMigrate(&model.User{},&model.Order{})
	// if err != nil {
	// 	log.Fatal("数据表迁移失败",err)
	// }
	// user := model.User{
	// 	UserName: "lemon",
	// }
	// db.Create(&user)
	// order := []model.Order{
	// 	{
	// 		UserID : user.ID,
	// 		BookName: "斗破苍穹",
	// 	},
	// 	{
	// 		UserID: user.ID,
	// 		BookName: "元尊",
	// 	},
	// }
	// db.Create(&order)
	// db.Preload("Orders").First(&user,1)
	// fmt.Println(user.ID,user.Orders[0].BookName,user.Orders[1].BookName)
    
//学习delete
	// var book model.Book
    // result := db.Where("id = ?",2).Delete(&book)
	// if result.Error != nil {
	// 	fmt.Println("删除失败",result.Error)
	// 	return
	// }
	// row := db.Where("id = ?",2).Find(&book).RowsAffected
    // if row == 0 {
	// 	fmt.Println("书不存在")
	// }
	// fmt.Println(book.BookName)

	db.AutoMigrate(&model.Student{},&model.Course{})
	student := model.Student{
		Name : "lemon",
		Courses: []model.Course{
			{
				CourseName : "C语言",
			},
			{
				CourseName: "习概",
			},
		},
	}
	db.Create(&student)
	db.Preload("Courses").First(&student)
	fmt.Println(student.Name,student.Courses[0].CourseName)
	
}
