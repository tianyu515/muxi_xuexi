package repository

import (
	"library_system/model"

	//"gorm.io/gorm"
)

func ReadBook(name string, book *model.Book) error {
	return db.Where("bookname = ?",name).First(book).Error
}

func CreateBook(book *model.Book) error {
	result := db.Create(book) 
	return result.Error
}

func UpdateBook(book *model.Book) error {
	return db.Model(book).Update("stock",book.Stock).Error
}

func DeleteBook(name string, book *model.Book) error {
	return db.Where("bookname = ?",name).Delete(book).Error
}
