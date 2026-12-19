package service
import(
	//"fmt"
	"errors"
	"library_system/repository"
	"library_system/model"
	"strings"
)

// type BookAdd struct{
// 	BookName string `json:"bookname"`
// 	Stock    uint   `json:"stock"`
// 	Author   string `json:"author"`
// }

var (
	ErrBookInfoEmpty = errors.New("书名,或作者名不能为空")
	ErrNegativeStock = errors.New("库存不能为负数")
)

func Read(books *model.Book ) error {
	books.BookName = strings.TrimSpace(books.BookName)
	if books.BookName == "" {
		return ErrBookInfoEmpty
	}
	return repository.ReadBook(books.BookName,books)
   }

func Create(books *model.Book) error{
    books.BookName = strings.TrimSpace(books.BookName)
	books.Author = strings.TrimSpace(books.Author)
	if books.Author == "" || books.BookName == "" {
		return ErrBookInfoEmpty
	}
	if books.Stock < 0 {
		
		return ErrNegativeStock
	}
    return repository.CreateBook(books) 
}

func Update(books *model.Book) error{
	if books.Stock < 0 {
		return ErrNegativeStock
	}
	return repository.UpdateBook(books)
}

func Delete(books *model.Book) error{
	books.BookName = strings.TrimSpace(books.BookName)
	if books.BookName == "" {
		return ErrBookInfoEmpty
	}
	return repository.DeleteBook(books.BookName,books)
}