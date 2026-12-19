package model
import"gorm.io/gorm"

type Student struct{
	gorm.Model
	Name string
	Courses []Course `gorm:"many2many:student_courses"`
}

type Course struct{
	gorm.Model
	CourseName string
	Students []Student  `gorm:"many2many:student_courses"`
}