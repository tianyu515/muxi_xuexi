package model
import"gorm.io/gorm"

type User struct{
	gorm.Model
	UserName string
	Orders []Order `gorm:"foreignKey:UserID"`
}

type Order struct{
	gorm.Model
	UserID uint
	BookName string
}

func (User) TableName() string{
	return "user1"
}