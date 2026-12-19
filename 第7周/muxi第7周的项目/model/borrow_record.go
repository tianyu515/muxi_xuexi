package model
import(
	"gorm.io/gorm"
)

type Users struct{
	gorm.Model
	UserName string `goem:"varchar(50);not null"`
	Books []Books `gorm:"many2many:user_books"`
}

type Books struct{
	gorm.Model
	BookName string `goem:"varchar(50);not null"`
    Users []Users  `gorm:"many2many:user_books"`
}