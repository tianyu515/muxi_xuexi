package main
import(
	"gorm.io/gorm"
	"gorm.io/driver/mysql"
	"os"
	"log"
	"library_system/model"
	"library_system/repository"
	"library_system/router"
)

func main() {
	dsn := os.Getenv("mysql_dsn")
	db,err := gorm.Open(mysql.Open(dsn),&gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	sqlDB,err := db.DB()
    if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	err = db.AutoMigrate(&model.User{})
	if err != nil {
		log.Fatal("数据库迁移失败",err)
	}
	err = db.AutoMigrate(&model.Book{})
	if err != nil {
		log.Fatal("数据库迁移失败",err)
	}
    repository.Init(db)
	err = repository.CreateAdmin()
	if err != nil {
		log.Fatal("创建管理员失败")
	}
	err = db.AutoMigrate(&model.Books{},&model.Users{})
	if err != nil {
		log.Fatal("数据库迁移失败",err)
	}
	r := router.Router()
	err = r.Run(":8081")
	if err != nil {
		log.Fatal("启动失败")
	}
}