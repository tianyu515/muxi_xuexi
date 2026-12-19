package model
import"gorm.io/gorm"

type Book struct{
	gorm.Model
	BookName string `gorm:"type:varchar(50)"`
	Stock int `gorm:"default:0"`
	//Author string `gorm:"not null;type:varchar(50)"`
}
func (Book) TableName() string {
	return "book"
}
