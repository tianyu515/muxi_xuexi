package service
import(
	"library_system/repository"
	"library_system/model"
	"strings"
	"errors"
)

var ErrUserNameEmpty = errors.New("用户名不能为空")
var ErrBookEmpty = errors.New("书名不能为空")
func BorrowBook(user model.Users,book model.Book)  error{
	user.UserName = strings.TrimSpace(user.UserName)
	if user.UserName == "" {
        return ErrUserNameEmpty
	}
	book.BookName = strings.TrimSpace(book.BookName)
	if book.BookName == "" {
		 return ErrBookEmpty
	}
	return repository.BorrowBook(&user,&book)
}

func ReturnBook(user model.Users,book model.Book)  error{
	user.UserName = strings.TrimSpace(user.UserName)
	if user.UserName == "" {
        return ErrUserNameEmpty
	}
	book.BookName = strings.TrimSpace(book.BookName)
	if book.BookName == "" {
		 return ErrBookEmpty
	}
	return repository.BorrowBook(&user,&book)
}

