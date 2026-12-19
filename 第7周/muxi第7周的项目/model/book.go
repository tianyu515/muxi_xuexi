package model
import(
	"gorm.io/gorm"
)

type Book struct{
	gorm.Model
	BookName string `gorm:"varchar(50);not null;uniqueIndex"`
	Author   string `gorm:"varchar(50);not null;uniqueIndex"`
	Stock    int   `gorm:"not null;default 0"`
}