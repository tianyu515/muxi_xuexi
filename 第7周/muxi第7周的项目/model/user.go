package model
import(
	"gorm.io/gorm"
)

type User struct{
	gorm.Model
	UserName string `gorm:"varchar(50);not null;uniqueIndex"`
	PasswordHash string `gorm:"size:255;not null"`
	Role string `gorm:"size:16;not null;default user"`
}
